package vm

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"time"
)

// SuiteResult records one case outcome.
type SuiteResult struct {
	ID     string
	OK     bool
	Detail string
}

// RunPacketSuite executes P-01..P-07 against live peers. DUT must already
// have the lab policy applied. mgmtSSH may be nil to skip P-07.
func RunPacketSuite(mgmtSSH *SSHTarget) []SuiteResult {
	var out []SuiteResult
	out = append(out, runP01())
	out = append(out, runP02())
	out = append(out, runP03())
	out = append(out, runP04())
	out = append(out, runP05())
	out = append(out, runP06())
	if mgmtSSH != nil {
		out = append(out, runP07(*mgmtSSH))
	}
	return out
}

func runP01() SuiteResult {
	srv, log, err := StartTCPServer(NSWAN, WANPeer4+":18080", 8*time.Second)
	if err != nil {
		return fail("P-01", err.Error())
	}
	defer stopCmd(srv)
	res := TCPConnect(NSLAN, WANPeer4+":18080", 3*time.Second)
	if !res.OK {
		return fail("P-01", "lan->wan IPv4 TCP blocked: "+res.Detail)
	}
	if _, err := WaitPeer(log, 3*time.Second); err != nil {
		return fail("P-01", err.Error())
	}
	return pass("P-01", "lan->wan IPv4 TCP allowed")
}

func runP02() SuiteResult {
	srv, _, err := StartTCPServer(NSLAN, LANClient4+":18081", 6*time.Second)
	if err != nil {
		return fail("P-02", err.Error())
	}
	defer stopCmd(srv)
	res := TCPConnect(NSWAN, LANClient4+":18081", 3*time.Second)
	if res.OK {
		return fail("P-02", "wan->lan IPv4 TCP unexpectedly allowed")
	}
	return pass("P-02", "wan->lan IPv4 denied: "+res.Detail)
}

func runP03() SuiteResult {
	srv, log, err := StartTCPServer(NSWAN, "["+WANPeer6+"]:18080", 8*time.Second)
	if err != nil {
		return fail("P-03", err.Error())
	}
	defer stopCmd(srv)
	res := TCPConnect(NSLAN, "["+WANPeer6+"]:18080", 3*time.Second)
	if !res.OK {
		return fail("P-03", "lan->wan IPv6 TCP blocked: "+res.Detail)
	}
	if _, err := WaitPeer(log, 3*time.Second); err != nil {
		return fail("P-03", err.Error())
	}
	return pass("P-03", "lan->wan IPv6 TCP allowed")
}

func runP04() SuiteResult {
	srv, _, err := StartTCPServer(NSLAN, "["+LANClient6+"]:18081", 6*time.Second)
	if err != nil {
		return fail("P-04", err.Error())
	}
	defer stopCmd(srv)
	res := TCPConnect(NSWAN, "["+LANClient6+"]:18081", 3*time.Second)
	if res.OK {
		return fail("P-04", "wan->lan IPv6 TCP unexpectedly allowed")
	}
	return pass("P-04", "wan->lan IPv6 denied: "+res.Detail)
}

func runP05() SuiteResult {
	srv, log, err := StartTCPServer(NSWAN, WANPeer4+":18082", 8*time.Second)
	if err != nil {
		return fail("P-05", err.Error())
	}
	defer stopCmd(srv)
	res := TCPConnect(NSLAN, WANPeer4+":18082", 3*time.Second)
	if !res.OK {
		return fail("P-05", "connect failed: "+res.Detail)
	}
	peer, err := WaitPeer(log, 3*time.Second)
	if err != nil {
		return fail("P-05", err.Error())
	}
	if peer != DUTWAN4 {
		return fail("P-05", fmt.Sprintf("wan saw source %s, want masquerade %s", peer, DUTWAN4))
	}
	return pass("P-05", "masquerade source "+peer)
}

func runP06() SuiteResult {
	srv, log, err := StartTCPServer(NSLAN, LANClient4+":443", 8*time.Second)
	if err != nil {
		return fail("P-06", err.Error())
	}
	defer stopCmd(srv)
	res := TCPConnect(NSWAN, DUTWAN4+":443", 3*time.Second)
	if !res.OK {
		return fail("P-06", "DNAT connect failed: "+res.Detail)
	}
	peer, err := WaitPeer(log, 3*time.Second)
	if err != nil {
		return fail("P-06", err.Error())
	}
	return pass("P-06", "DNAT reached lan host from "+peer)
}

func runP07(t SSHTarget) SuiteResult {
	if err := WaitSSH(t, 20*time.Second); err != nil {
		return fail("P-07", err.Error())
	}
	return pass("P-07", "mgmt SSH works after apply")
}

// RetestAllowDeny is P-09 after the second policy: P-01 must fail.
func RetestAllowDeny() []SuiteResult {
	p01 := runP01()
	if p01.OK {
		return []SuiteResult{fail("P-09", "lan->wan still allowed after deny policy")}
	}
	return []SuiteResult{pass("P-09", "second policy drops lan->wan")}
}

func pass(id, detail string) SuiteResult { return SuiteResult{ID: id, OK: true, Detail: detail} }
func fail(id, detail string) SuiteResult { return SuiteResult{ID: id, OK: false, Detail: detail} }

func stopCmd(cmd *exec.Cmd) {
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}
}

// CompileLab writes linux or mikrotik artifacts for a testdata/vm policy.
func CompileLab(root, policy, target, outDir string) error {
	res, err := CompilePolicy(filepath.Join(root, policy), target)
	if err != nil {
		return err
	}
	return WriteArtifacts(outDir, res.Artifacts)
}

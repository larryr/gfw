package vm

import (
	"fmt"
	"time"
)

func tcpAllow(id, srcNS, dstNS, dst string, title string) SuiteResult {
	srv, log, err := StartTCPServer(dstNS, dst, 8*time.Second)
	if err != nil {
		return fail(id, err.Error())
	}
	defer stopCmd(srv)
	res := TCPConnect(srcNS, dst, 4*time.Second)
	if !res.OK {
		return fail(id, title+" blocked: "+res.Detail)
	}
	if _, err := WaitPeer(log, 3*time.Second); err != nil {
		return fail(id, err.Error())
	}
	return pass(id, title+" allowed")
}

func tcpAllow6(id, srcNS, dstNS, dst, title string) SuiteResult {
	return tcpAllow(id, srcNS, dstNS, dst, title)
}

func tcpDeny(id, srcNS, dstNS, dst, title string) SuiteResult {
	srv, _, err := StartTCPServer(dstNS, dst, 6*time.Second)
	if err != nil {
		return fail(id, err.Error())
	}
	defer stopCmd(srv)
	res := TCPConnect(srcNS, dst, 3*time.Second)
	if res.OK {
		return fail(id, title+": unexpectedly allowed")
	}
	return pass(id, title+": "+res.Detail)
}

func tcpDNAT(id, srcNS, dstNS, connect, listen, title string) SuiteResult {
	srv, log, err := StartTCPServer(dstNS, listen, 8*time.Second)
	if err != nil {
		return fail(id, err.Error())
	}
	defer stopCmd(srv)
	res := TCPConnect(srcNS, connect, 4*time.Second)
	if !res.OK {
		return fail(id, title+" blocked: "+res.Detail)
	}
	if _, err := WaitPeer(log, 3*time.Second); err != nil {
		return fail(id, err.Error())
	}
	return pass(id, title+" allowed")
}

func tcpMasq(id, srcNS, dstNS, dst, wantPeer string) SuiteResult {
	srv, log, err := StartTCPServer(dstNS, dst, 8*time.Second)
	if err != nil {
		return fail(id, err.Error())
	}
	defer stopCmd(srv)
	res := TCPConnect(srcNS, dst, 4*time.Second)
	if !res.OK {
		return fail(id, "connect failed: "+res.Detail)
	}
	peer, err := WaitPeer(log, 3*time.Second)
	if err != nil {
		return fail(id, err.Error())
	}
	if peer != wantPeer {
		return fail(id, fmt.Sprintf("wan saw source %s, want masquerade %s", peer, wantPeer))
	}
	return pass(id, "masquerade source "+peer)
}

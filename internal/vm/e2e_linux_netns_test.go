//go:build vm || qemu

package vm

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLinuxNetnsPacketLab(t *testing.T) {
	skipIfNoNet(t)
	root := e2eRoot(t)
	art := filepath.Join(workDir(t, "linux-netns"), "compile")
	if err := CompileLab(root, "testdata/vm/linux-lab.gfw", "linux", art); err != nil {
		t.Fatal(err)
	}
	if err := SetupNetnsDUT(); err != nil {
		CleanupLab()
		t.Fatal(err)
	}
	t.Cleanup(CleanupLab)

	if err := ApplyLinuxNetns(art); err != nil {
		_ = SaveFailure(CaseDir(root, "linux-netns", "apply"), DumpLinuxNetns())
		t.Fatal(err)
	}

	results := RunPacketSuite(nil)
	if failed(results) {
		_ = SaveFailure(CaseDir(root, "linux-netns", "packets"), DumpLinuxNetns())
	}
	reportSuite(t, results)

	deny := filepath.Join(workDir(t, "linux-netns"), "deny")
	if err := CompileLab(root, "testdata/vm/linux-lab-deny.gfw", "linux", deny); err != nil {
		t.Fatal(err)
	}
	if err := ApplyLinuxNetns(deny); err != nil {
		t.Fatal(err)
	}
	reportSuite(t, RetestAllowDeny())

	if err := ApplyLinuxNetns(art); err != nil {
		t.Fatal(err)
	}
	reportSuite(t, []SuiteResult{runP01()})

	// P-10: a bad nft -f must leave the previous gfw tables in place.
	bad := filepath.Join(art, "bad.nft")
	if err := os.WriteFile(bad, []byte("this is not nft syntax\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Netns(NSDUT, "nft", "-f", bad); err == nil {
		t.Fatal("P-10: bad nft -f should fail")
	}
	p01 := runP01()
	if !p01.OK {
		_ = SaveFailure(CaseDir(root, "linux-netns", "P-10"), DumpLinuxNetns())
		t.Fatalf("P-10: previous ruleset lost after failed nft -f: %s", p01.Detail)
	}
	t.Log("P-10 PASS previous nft ruleset survived bad nft -f")
}

func failed(results []SuiteResult) bool {
	for _, r := range results {
		if !r.OK {
			return true
		}
	}
	return false
}

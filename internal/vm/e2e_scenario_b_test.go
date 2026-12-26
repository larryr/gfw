//go:build vm || qemu

package vm

import (
	"path/filepath"
	"testing"
)

func TestScenarioBMultiBranch(t *testing.T) {
	skipIfNoNet(t)
	skipIfNoQEMU(t)
	root := e2eRoot(t)
	work := workDir(t, "scenario-b")
	hqArt := filepath.Join(work, "hq")
	brArt := filepath.Join(work, "branch")
	compileExample(t, root, "examples/03-smb-multi-branch/hq-router.gfw", "linux", hqArt)
	compileExample(t, root, "examples/03-smb-multi-branch/branch-a-router-chr.gfw", "mikrotik", brArt)

	fab := BranchFabric()
	if err := fab.Setup(); err != nil {
		fab.Cleanup()
		t.Fatal(err)
	}
	t.Cleanup(fab.Cleanup)

	_, hqSSH := bootLinuxGuest(t, root, filepath.Join(work, "hq-vm"), "hq", "gfw-hq", "gfw-hq-linux", SSHPortHQ, HQLinuxCloudNICs(), HQLinuxNICs(), 768)
	_, brSSH := bootCHRGuest(t, root, filepath.Join(work, "br-vm"), "branch-chr", "192.0.2.2", BranchCHRNICs())

	hqMgmt := SSHTarget{User: SSHUserLinux, Host: "192.0.2.1", Key: hqSSH.Key, NetNS: "gfw-s-mgmt"}
	applyLinux(t, hqSSH, hqMgmt, hqArt)
	applyCHR(t, brSSH, brArt)
	reportSuite(t, RunBranchSuite())
}

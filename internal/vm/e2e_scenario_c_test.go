//go:build vm || qemu

package vm

import (
	"path/filepath"
	"testing"
)

func TestScenarioCCloudHybrid(t *testing.T) {
	skipIfNoNet(t)
	skipIfNoQEMU(t)
	root := e2eRoot(t)
	work := workDir(t, "scenario-c")
	onArt := filepath.Join(work, "onprem")
	clArt := filepath.Join(work, "cloud")
	compileExample(t, root, "examples/04-cloud-hybrid/onprem-gw.gfw", "linux", onArt)
	compileExample(t, root, "examples/04-cloud-hybrid/cloud-edge.gfw", "linux", clArt)

	fab := CloudFabric()
	if err := fab.Setup(); err != nil {
		fab.Cleanup()
		t.Fatal(err)
	}
	t.Cleanup(fab.Cleanup)

	_, onSSH := bootLinuxGuest(t, root, filepath.Join(work, "on-vm"), "onprem", "gfw-onprem", "gfw-onprem-linux", SSHPortHQ, OnPremCloudNICs(), OnPremLinuxNICs(), 768)
	_, clSSH := bootLinuxGuest(t, root, filepath.Join(work, "cl-vm"), "cloud", "gfw-cloud", "gfw-cloud-linux", SSHPortPeer, CloudEdgeCloudNICs(), CloudEdgeLinuxNICs(), 768)

	onMgmt := SSHTarget{User: SSHUserLinux, Host: "192.0.2.1", Key: onSSH.Key, NetNS: "gfw-s-mgmt"}
	clMgmt := SSHTarget{User: SSHUserLinux, Host: "192.0.2.2", Key: clSSH.Key, NetNS: "gfw-s-mgmt"}
	applyLinux(t, onSSH, onMgmt, onArt)
	applyLinux(t, clSSH, clMgmt, clArt)
	reportSuite(t, RunCloudSuite())
}

//go:build vm || qemu

package vm

import (
	"path/filepath"
	"testing"
)

func TestScenarioAHomeLinux(t *testing.T) {
	skipIfNoNet(t)
	skipIfNoQEMU(t)
	root := e2eRoot(t)
	work := workDir(t, "scenario-a-linux")
	art := filepath.Join(work, "compile")
	compileExample(t, root, "examples/01-home-lab/home-router.gfw", "linux", art)

	fab := HomeFabric()
	if err := fab.Setup(); err != nil {
		fab.Cleanup()
		t.Fatal(err)
	}
	t.Cleanup(fab.Cleanup)

	_, ssh := bootLinuxGuest(t, root, work, "home-linux", "gfw-home", "gfw-home-linux", SSHPortHQ, HomeLinuxCloudNICs(), HomeLinuxNICs(), 768)
	mgmt := SSHTarget{User: SSHUserLinux, Host: "192.0.2.1", Key: ssh.Key, NetNS: "gfw-h-mgmt"}
	applyLinux(t, ssh, mgmt, art)
	results := RunHomeSuite(&mgmt)
	reportSuite(t, results)
}

func TestScenarioAHomeCHR(t *testing.T) {
	skipIfNoNet(t)
	skipIfNoQEMU(t)
	root := e2eRoot(t)
	work := workDir(t, "scenario-a-chr")
	art := filepath.Join(work, "compile")
	compileExample(t, root, "examples/01-home-lab/home-router-chr.gfw", "mikrotik", art)

	fab := HomeFabric()
	if err := fab.Setup(); err != nil {
		fab.Cleanup()
		t.Fatal(err)
	}
	t.Cleanup(fab.Cleanup)

	_, ssh := bootCHRGuest(t, root, work, "home-chr", "192.0.2.1", HomeCHRNICs())
	applyCHR(t, ssh, art)
	results := RunHomeSuite(&ssh)
	reportSuite(t, results)
}

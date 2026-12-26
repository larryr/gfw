//go:build vm || qemu

package vm

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func compileExample(t *testing.T, root, rel, target, out string) {
	t.Helper()
	res, err := CompilePolicy(filepath.Join(root, rel), target)
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteArtifacts(out, res.Artifacts); err != nil {
		t.Fatal(err)
	}
}

func bootLinuxGuest(t *testing.T, root, work, name, host, inst string, port int, cloud []CloudNIC, nics []NIC, mem int) (*Guest, SSHTarget) {
	t.Helper()
	disk, seed, ssh, err := PrepareLinuxNode(root, work, name, host, inst, port, cloud)
	if err != nil {
		t.Fatal(err)
	}
	serial := filepath.Join(work, name+"-serial.log")
	_ = os.MkdirAll(filepath.Dir(serial), 0755)
	guest, err := StartQEMU(QEMUConfig{
		Disk: disk, SeedISO: seed, SerialLog: serial, NICs: nics, MemoryMB: mem,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = guest.Stop() })
	if err := WaitSSH(ssh, BootTimeout()); err != nil {
		t.Fatalf("%s SSH: %v", name, err)
	}
	if out, err := SSH(ssh, "command -v nft && command -v ip"); err != nil {
		t.Fatalf("%s missing nft/ip: %v\n%s", name, err, out)
	}
	return guest, ssh
}

func bootCHRGuest(t *testing.T, root, work, name, mgmtIP string, nics []NIC) (*Guest, SSHTarget) {
	t.Helper()
	disk, err := PrepareCHRNode(root, work, name)
	if err != nil {
		t.Fatal(err)
	}
	serial := filepath.Join(work, name+"-serial.log")
	guest, err := StartQEMU(QEMUConfig{
		Disk: disk, SerialLog: serial, NICs: nics, MemoryMB: 512, SMP: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = guest.Stop() })
	if err := ProvisionCHRMgmt(guest.Serial, BootTimeout(), mgmtIP, CHRMGMT); err != nil {
		t.Fatalf("%s CHR provision: %v\n%s", name, err, guest.Serial.Snapshot())
	}
	ssh := SSHTarget{User: SSHUserCHR, Host: mgmtIP, Password: CHRPassword, NetNS: "gfw-s-mgmt"}
	if name == "home-chr" {
		ssh.NetNS = "gfw-h-mgmt"
	}
	if err := WaitSSH(ssh, BootTimeout()); err != nil {
		t.Fatalf("%s CHR SSH: %v", name, err)
	}
	return guest, ssh
}

func applyLinux(t *testing.T, bootstrap, mgmt SSHTarget, art string) {
	t.Helper()
	if err := ApplyLinuxSSHMgmt(bootstrap, mgmt, art); err != nil {
		dump, _ := SSH(mgmt, "sudo nft list ruleset; ip addr; ip route")
		t.Fatalf("linux apply: %v\n%s", err, dump)
	}
	time.Sleep(2 * time.Second)
}

func applyCHR(t *testing.T, ssh SSHTarget, art string) {
	t.Helper()
	out, err := ImportCHR(ssh, filepath.Join(art, "gfw.rsc"))
	if err != nil {
		t.Fatalf("CHR import: %v\n%s\n%s", err, out, CHRExport(ssh))
	}
	time.Sleep(2 * time.Second)
}

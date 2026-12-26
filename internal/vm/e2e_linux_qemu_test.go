//go:build vm || qemu

package vm

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLinuxQEMUPacketLab(t *testing.T) {
	skipIfNoNet(t)
	skipIfNoQEMU(t)
	root := e2eRoot(t)
	work := workDir(t, "linux-qemu")
	art := filepath.Join(work, "compile")
	if err := CompileLab(root, "testdata/vm/linux-lab.gfw", "linux", art); err != nil {
		t.Fatal(err)
	}
	if err := SetupQEMUPeers(); err != nil {
		CleanupLab()
		t.Fatal(err)
	}
	t.Cleanup(CleanupLab)

	disk, seed, sshBoot, err := PrepareLinuxDisk(root, work)
	if err != nil {
		t.Fatal(err)
	}
	serial := filepath.Join(CaseDir(root, "linux-qemu", "boot"), "serial.log")
	_ = os.MkdirAll(filepath.Dir(serial), 0755)
	guest, err := StartQEMU(QEMUConfig{
		Disk:      disk,
		SeedISO:   seed,
		SerialLog: serial,
		NICs:      LinuxNICs(),
		MemoryMB:  1024,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = guest.Stop() })

	if err := WaitSSH(sshBoot, BootTimeout()); err != nil {
		_ = SaveFailure(CaseDir(root, "linux-qemu", "boot"), map[string][]byte{
			"error": []byte(err.Error()),
		})
		t.Fatalf("R-VM-01 Linux guest SSH: %v", err)
	}
	if out, err := SSH(sshBoot, "command -v nft && command -v ip"); err != nil {
		t.Fatalf("guest missing nft/ip: %v\n%s", err, out)
	}
	if err := ApplyLinuxSSH(sshBoot, art); err != nil {
		dump, _ := SSH(sshBoot, "sudo nft list ruleset; ip addr; ip route")
		_ = SaveFailure(CaseDir(root, "linux-qemu", "apply"), map[string][]byte{"guest": []byte(dump)})
		t.Fatal(err)
	}

	mgmt := SSHTarget{User: SSHUserLinux, Host: DUTMGMT4, Key: sshBoot.Key, NetNS: NSMGMT}
	results := RunPacketSuite(&mgmt)
	if failed(results) {
		dump, _ := SSH(sshBoot, "sudo nft list ruleset; ip addr")
		_ = SaveFailure(CaseDir(root, "linux-qemu", "packets"), map[string][]byte{"guest": []byte(dump)})
	}
	reportSuite(t, results)

	deny := filepath.Join(work, "deny")
	if err := CompileLab(root, "testdata/vm/linux-lab-deny.gfw", "linux", deny); err != nil {
		t.Fatal(err)
	}
	if err := ApplyLinuxSSH(sshBoot, deny); err != nil {
		t.Fatal(err)
	}
	reportSuite(t, RetestAllowDeny())

	if err := ApplyLinuxSSH(sshBoot, art); err != nil {
		t.Fatal(err)
	}
	if _, err := SSH(sshBoot, "echo 'not nft' | sudo tee /tmp/gfw/bad.nft >/dev/null; sudo nft -f /tmp/gfw/bad.nft"); err == nil {
		t.Fatal("P-10: bad nft -f should fail")
	}
	time.Sleep(200 * time.Millisecond)
	p01 := runP01()
	if !p01.OK {
		t.Fatalf("P-10: %s", p01.Detail)
	}
	t.Log("P-10 PASS")
}

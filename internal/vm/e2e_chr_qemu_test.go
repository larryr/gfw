//go:build vm || qemu

package vm

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMikroTikCHRPacketLab(t *testing.T) {
	skipIfNoNet(t)
	skipIfNoQEMU(t)
	root := e2eRoot(t)
	work := workDir(t, "chr-qemu")
	art := filepath.Join(work, "compile")
	if err := CompileLab(root, "testdata/vm/mikrotik-lab.gfw", "mikrotik", art); err != nil {
		t.Fatal(err)
	}
	if err := SetupQEMUPeers(); err != nil {
		CleanupLab()
		t.Fatal(err)
	}
	t.Cleanup(CleanupLab)

	disk, err := PrepareCHRDisk(root, work)
	if err != nil {
		t.Fatal(err)
	}
	serial := filepath.Join(CaseDir(root, "chr-qemu", "boot"), "serial.log")
	_ = os.MkdirAll(filepath.Dir(serial), 0755)
	guest, err := StartQEMU(QEMUConfig{
		Disk:      disk,
		SerialLog: serial,
		NICs:      CHRNICs(),
		MemoryMB:  512,
		SMP:       1,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = guest.Stop() })

	if err := ProvisionCHR(guest.Serial, BootTimeout()); err != nil {
		_ = SaveFailure(CaseDir(root, "chr-qemu", "boot"), map[string][]byte{
			"serial": []byte(guest.Serial.Snapshot()),
			"error":  []byte(err.Error()),
		})
		t.Fatalf("R-VM-02 CHR boot/provision: %v", err)
	}

	ssh := SSHTarget{User: SSHUserCHR, Host: DUTMGMT4, Password: CHRPassword, NetNS: NSMGMT}
	if err := WaitSSH(ssh, BootTimeout()); err != nil {
		t.Fatalf("CHR SSH on mgmt: %v", err)
	}
	out, err := ImportCHR(ssh, filepath.Join(art, "gfw.rsc"))
	if err != nil {
		_ = SaveFailure(CaseDir(root, "chr-qemu", "import"), map[string][]byte{
			"import": []byte(out),
			"export": []byte(CHRExport(ssh)),
		})
		t.Fatal(err)
	}
	t.Logf("CHR import:\n%s", out)

	export1 := CHRExport(ssh)
	n1 := CountGFWComments(export1)
	if n1 == 0 {
		t.Fatal("CHR export missing gfw: tags")
	}
	out2, err := ImportCHR(ssh, filepath.Join(art, "gfw.rsc"))
	if err != nil {
		t.Fatalf("idempotent re-import: %v\n%s", err, out2)
	}
	export2 := CHRExport(ssh)
	n2 := CountGFWComments(export2)
	if n2 != n1 {
		t.Fatalf("idempotent re-import changed gfw: count %d -> %d", n1, n2)
	}

	results := RunPacketSuite(&ssh)
	if failed(results) {
		_ = SaveFailure(CaseDir(root, "chr-qemu", "packets"), map[string][]byte{
			"export": []byte(CHRExport(ssh)),
		})
	}
	reportSuite(t, results)

	deny := filepath.Join(work, "deny")
	if err := CompileLab(root, "testdata/vm/mikrotik-lab-deny.gfw", "mikrotik", deny); err != nil {
		t.Fatal(err)
	}
	if _, err := ImportCHR(ssh, filepath.Join(deny, "gfw.rsc")); err != nil {
		t.Fatal(err)
	}
	reportSuite(t, RetestAllowDeny())
}

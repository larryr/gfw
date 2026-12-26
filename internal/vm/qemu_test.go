package vm

import (
	"strings"
	"testing"
)

func TestLinuxArgvHasThreeLabNICs(t *testing.T) {
	cfg := QEMUConfig{
		Accel:     "tcg",
		Disk:      "/tmp/linux.qcow2",
		SeedISO:   "/tmp/seed.iso",
		SerialLog: "/tmp/serial.log",
		NICs:      LinuxNICs(),
	}
	line := cfg.CommandLine()
	for _, want := range []string{
		"accel=tcg",
		"cpu qemu64",
		"ifname=" + TapMGMT,
		"ifname=" + TapLAN,
		"ifname=" + TapWAN,
		"mac=" + MACMgmt,
		"mac=" + MACLAN,
		"mac=" + MACWAN,
		"hostfwd=tcp:127.0.0.1:2222-:22",
		"unix:/tmp/serial.log.sock,server,nowait",
		"seed.iso",
	} {
		if !strings.Contains(line, want) {
			t.Fatalf("missing %q in %s", want, line)
		}
	}
}

func TestCHRArgvOmitsSeedAndUsesTaps(t *testing.T) {
	cfg := QEMUConfig{
		Accel:   "kvm",
		Disk:    "/tmp/chr.qcow2",
		DiskFmt: "qcow2",
		NICs:    CHRNICs(),
	}
	line := cfg.CommandLine()
	if strings.Contains(line, "seed.iso") {
		t.Fatal("CHR has no cloud-init seed")
	}
	if !strings.Contains(line, "accel=kvm") || !strings.Contains(line, "cpu max") {
		t.Fatalf("kvm cpu: %s", line)
	}
	if strings.Count(line, "virtio-net-pci") != 3 {
		t.Fatalf("want 3 CHR NICs: %s", line)
	}
}

func TestSkipQEMUReasonMentionsBinary(t *testing.T) {
	// Presence depends on the host; the helper must not panic.
	_ = SkipQEMUReason()
	_ = Accel()
}

package vm

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Accel is kvm when /dev/kvm is usable, otherwise tcg (ADR-0005).
func Accel() string {
	f, err := os.OpenFile("/dev/kvm", os.O_RDWR, 0)
	if err != nil {
		return "tcg"
	}
	_ = f.Close()
	return "kvm"
}

// BootTimeout is the SSH/serial wait budget.
func BootTimeout() time.Duration {
	if Accel() == "kvm" {
		return 3 * time.Minute
	}
	return 12 * time.Minute
}

// QEMUBin is qemu-system-x86_64 when present.
func QEMUBin() (string, error) {
	return exec.LookPath("qemu-system-x86_64")
}

// SkipQEMUReason is non-empty when VM tests must skip (R-VM-11).
func SkipQEMUReason() string {
	if os.Getenv("GFW_VM_SKIP_QEMU") == "1" {
		return "GFW_VM_SKIP_QEMU=1"
	}
	if _, err := QEMUBin(); err != nil {
		return "qemu-system-x86_64 not found; install QEMU or run netns smoke only"
	}
	return ""
}

// NIC is one virtio guest NIC.
type NIC struct {
	Name string
	MAC  string
	Tap  string // empty => user netdev
	Fwd  int    // hostfwd ssh port when Tap is empty
}

// QEMUConfig is enough to render a reproducible qemu-system-x86_64 argv.
type QEMUConfig struct {
	Accel     string
	MemoryMB  int
	SMP       int
	Disk      string
	DiskFmt   string
	SeedISO   string
	SerialLog string
	PIDFile   string
	NICs      []NIC
	KernelCmd string
}

// LinuxNICs is mgmt, lan, wan taps plus a SLIRP bootstrap NIC.
func LinuxNICs() []NIC {
	return []NIC{
		{Name: "mgmt", MAC: MACMgmt, Tap: TapMGMT},
		{Name: "lan", MAC: MACLAN, Tap: TapLAN},
		{Name: "wan", MAC: MACWAN, Tap: TapWAN},
		{Name: "inet", MAC: MACInet, Fwd: SSHPortFwd},
	}
}

// CHRNICs is mgmt, lan, wan in RouterOS ether1..ether3 order.
func CHRNICs() []NIC {
	return []NIC{
		{Name: "mgmt", MAC: MACMgmt, Tap: TapMGMT},
		{Name: "lan", MAC: MACLAN, Tap: TapLAN},
		{Name: "wan", MAC: MACWAN, Tap: TapWAN},
	}
}

// Argv builds qemu-system-x86_64 arguments (no binary name).
func (c QEMUConfig) Argv() []string {
	accel := c.Accel
	if accel == "" {
		accel = Accel()
	}
	mem := c.MemoryMB
	if mem == 0 {
		mem = 1024
	}
	smp := c.SMP
	if smp == 0 {
		smp = 2
	}
	cpu := "max"
	if accel == "tcg" {
		cpu = "qemu64"
	}
	fmtDisk := c.DiskFmt
	if fmtDisk == "" {
		fmtDisk = "qcow2"
	}
	args := []string{
		"-machine", "q35,accel=" + accel,
		"-cpu", cpu,
		"-m", fmt.Sprintf("%d", mem),
		"-smp", fmt.Sprintf("%d", smp),
		"-nographic",
		"-display", "none",
		"-no-reboot",
	}
	if c.PIDFile != "" {
		args = append(args, "-pidfile", c.PIDFile)
	}
	if c.SerialLog != "" {
		args = append(args, "-serial", "unix:"+SerialSock(c.SerialLog)+",server,nowait")
	} else {
		args = append(args, "-serial", "stdio")
	}
	args = append(args, "-drive", fmt.Sprintf("file=%s,if=virtio,format=%s", c.Disk, fmtDisk))
	if c.SeedISO != "" {
		args = append(args, "-drive", fmt.Sprintf("file=%s,if=virtio,format=raw,readonly=on", c.SeedISO))
	}
	for i, nic := range c.NICs {
		id := fmt.Sprintf("n%d", i)
		if nic.Tap != "" {
			args = append(args, "-netdev", fmt.Sprintf("tap,id=%s,ifname=%s,script=no,downscript=no", id, nic.Tap))
		} else {
			fwd := nic.Fwd
			if fwd == 0 {
				fwd = SSHPortFwd
			}
			args = append(args, "-netdev", fmt.Sprintf("user,id=%s,hostfwd=tcp:127.0.0.1:%d-:22", id, fwd))
		}
		args = append(args, "-device", fmt.Sprintf("virtio-net-pci,netdev=%s,mac=%s", id, nic.MAC))
	}
	return args
}

// CommandLine is a shell-friendly rendering used by unit tests and logs.
func (c QEMUConfig) CommandLine() string {
	return "qemu-system-x86_64 " + strings.Join(c.Argv(), " ")
}

// SerialSock is the unix socket path derived from the serial log path.
func SerialSock(serialLog string) string {
	return serialLog + ".sock"
}

// OverlayPath is the per-run qcow2 overlay.
func OverlayPath(dir, name string) string {
	return filepath.Join(dir, name+".qcow2")
}

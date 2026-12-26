package vm

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Guest is a running QEMU process.
type Guest struct {
	Cmd    *exec.Cmd
	PID    int
	Serial *Serial
	Dir    string
}

// StartQEMU launches qemu-system-x86_64. Caller must Stop.
func StartQEMU(cfg QEMUConfig) (*Guest, error) {
	bin, err := QEMUBin()
	if err != nil {
		return nil, err
	}
	if cfg.SerialLog != "" {
		_ = os.Remove(SerialSock(cfg.SerialLog))
	}
	cmd := exec.Command(bin, cfg.Argv()...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	// QEMU tap open needs privileges.
	if os.Geteuid() != 0 {
		args := append([]string{"-n", bin}, cfg.Argv()...)
		cmd = exec.Command("sudo", args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	g := &Guest{Cmd: cmd, PID: cmd.Process.Pid, Dir: filepath.Dir(cfg.Disk)}
	if cfg.SerialLog != "" {
		sock := SerialSock(cfg.SerialLog)
		deadline := time.Now().Add(10 * time.Second)
		for time.Now().Before(deadline) {
			if _, err := os.Stat(sock); err == nil {
				_, _ = Sudo("chmod", "666", sock)
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		ser, err := DialSerial(sock, cfg.SerialLog, 15*time.Second)
		if err != nil {
			_ = g.Stop()
			return nil, err
		}
		g.Serial = ser
	}
	return g, nil
}

// Stop kills the guest and closes serial.
func (g *Guest) Stop() error {
	if g == nil {
		return nil
	}
	if g.Serial != nil {
		_ = g.Serial.Close()
	}
	if g.Cmd != nil && g.Cmd.Process != nil {
		_ = g.Cmd.Process.Signal(syscall.SIGTERM)
		done := make(chan struct{})
		go func() {
			_ = g.Cmd.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			_ = g.Cmd.Process.Kill()
			_ = g.Cmd.Wait()
		}
	}
	return nil
}

// MakeOverlay creates a qcow2 overlay on base.
func MakeOverlay(base, overlay string) error {
	_ = os.Remove(overlay)
	_, err := Run("qemu-img", "create", "-f", "qcow2", "-F", detectFormat(base), "-b", base, overlay)
	return err
}

func detectFormat(path string) string {
	out, err := Run("qemu-img", "info", path)
	if err != nil {
		return "qcow2"
	}
	if strings.Contains(out, "file format: raw") {
		return "raw"
	}
	return "qcow2"
}

// PrepareLinuxDisk copies/overlays the pinned cloud image.
func PrepareLinuxDisk(root, work string) (disk, seed string, key SSHTarget, err error) {
	return PrepareLinuxNode(root, work, "linux", "gfw-linux", "gfw-linux-lab", SSHPortFwd, nil)
}

// PrepareLinuxNode overlays Linux with a unique name, SSH port, and NIC map.
// nics nil uses the Branch 4 three-lab-NIC + SLIRP layout.
func PrepareLinuxNode(root, work, name, hostname, instanceID string, sshPort int, nics []CloudNIC) (disk, seed string, key SSHTarget, err error) {
	_, imgPath, err := EnsureNamed(root, "linux")
	if err != nil {
		return "", "", SSHTarget{}, err
	}
	if err := os.MkdirAll(work, 0755); err != nil {
		return "", "", SSHTarget{}, err
	}
	overlay := OverlayPath(work, name)
	if err := MakeOverlay(imgPath, overlay); err != nil {
		return "", "", SSHTarget{}, err
	}
	priv, pub, err := WriteTempKey(work)
	if err != nil {
		return "", "", SSHTarget{}, err
	}
	pubKey, err := os.ReadFile(pub)
	if err != nil {
		return "", "", SSHTarget{}, err
	}
	seedDir := filepath.Join(work, "seed")
	init := LinuxCloudInit(string(pubKey))
	if nics != nil {
		init = LinuxCloudInitNode(hostname, instanceID, string(pubKey), nics)
	}
	if err := WriteCloudInit(seedDir, init); err != nil {
		return "", "", SSHTarget{}, err
	}
	seed = filepath.Join(work, "seed.iso")
	if err := BuildSeedISO(seedDir, seed); err != nil {
		return "", "", SSHTarget{}, err
	}
	if sshPort == 0 {
		sshPort = SSHPortFwd
	}
	key = SSHTarget{User: SSHUserLinux, Host: "127.0.0.1", Port: sshPort, Key: priv}
	return overlay, seed, key, nil
}

// PrepareCHRDisk overlays the pinned CHR raw image.
func PrepareCHRDisk(root, work string) (string, error) {
	return PrepareCHRNode(root, work, "chr")
}

// PrepareCHRNode overlays CHR with a unique disk name.
func PrepareCHRNode(root, work, name string) (string, error) {
	_, imgPath, err := EnsureNamed(root, "chr")
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(work, 0755); err != nil {
		return "", err
	}
	overlay := OverlayPath(work, name)
	if err := MakeOverlay(imgPath, overlay); err != nil {
		return "", err
	}
	return overlay, nil
}

// ApplyLinuxSSH copies artifacts and runs the apply wrapper over SSH.
func ApplyLinuxSSH(t SSHTarget, artDir string) error {
	if err := copyLinuxArtifacts(t, artDir); err != nil {
		return err
	}
	out, err := SSH(t, "sudo sh /tmp/gfw/gfw.apply.sh")
	if err != nil {
		return fmt.Errorf("linux apply: %w\n%s", err, out)
	}
	return nil
}

// ApplyLinuxSSHMgmt copies and applies L3 over bootstrap SSH, then loads nft
// over the management path. Needed when the policy does not allow bootstrap
// SSH after default-drop input (SLIRP / user netdev).
func ApplyLinuxSSHMgmt(bootstrap, mgmt SSHTarget, artDir string) error {
	if err := copyLinuxArtifacts(bootstrap, artDir); err != nil {
		return err
	}
	l3 := filepath.Join(artDir, "gfw.l3.sh")
	body := `#!/bin/sh
set -eu
sysctl -p /tmp/gfw/gfw.sysctl
grep -v '^[[:space:]]*-6[[:space:]]' /tmp/gfw/gfw.ip > /tmp/gfw/gfw.ip.batch4
ip -batch /tmp/gfw/gfw.ip.batch4
sed -n 's/^[[:space:]]*-6[[:space:]]\{1,\}//p' /tmp/gfw/gfw.ip > /tmp/gfw/gfw.ip.batch6
if [ -s /tmp/gfw/gfw.ip.batch6 ]; then
  ip -6 -batch /tmp/gfw/gfw.ip.batch6
fi
`
	if err := os.WriteFile(l3, []byte(body), 0755); err != nil {
		return err
	}
	if err := SCPTo(bootstrap, l3, "/tmp/gfw/gfw.l3.sh"); err != nil {
		return err
	}
	out, err := SSH(bootstrap, "sudo sh /tmp/gfw/gfw.l3.sh")
	if err != nil {
		return fmt.Errorf("linux l3 apply: %w\n%s", err, out)
	}
	if err := WaitSSH(mgmt, 30*time.Second); err != nil {
		return fmt.Errorf("mgmt SSH after L3 apply: %w", err)
	}
	out, err = SSH(mgmt, "sudo nft -f /tmp/gfw/gfw.nft")
	if err != nil {
		return fmt.Errorf("linux nft apply: %w\n%s", err, out)
	}
	return nil
}

func copyLinuxArtifacts(t SSHTarget, artDir string) error {
	if _, err := SSH(t, "mkdir -p /tmp/gfw"); err != nil {
		return err
	}
	for _, name := range []string{"gfw.nft", "gfw.ip", "gfw.sysctl", "gfw.apply.sh", "gfw.rollback.sh"} {
		local := filepath.Join(artDir, name)
		if _, err := os.Stat(local); err != nil {
			continue
		}
		if err := SCPTo(t, local, "/tmp/gfw/"+name); err != nil {
			return err
		}
	}
	return nil
}

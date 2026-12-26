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
	_, imgPath, err := EnsureNamed(root, "linux")
	if err != nil {
		return "", "", SSHTarget{}, err
	}
	if err := os.MkdirAll(work, 0755); err != nil {
		return "", "", SSHTarget{}, err
	}
	overlay := OverlayPath(work, "linux")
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
	if err := WriteCloudInit(seedDir, LinuxCloudInit(string(pubKey))); err != nil {
		return "", "", SSHTarget{}, err
	}
	seed = filepath.Join(work, "seed.iso")
	if err := BuildSeedISO(seedDir, seed); err != nil {
		return "", "", SSHTarget{}, err
	}
	key = SSHTarget{User: SSHUserLinux, Host: "127.0.0.1", Port: SSHPortFwd, Key: priv}
	return overlay, seed, key, nil
}

// PrepareCHRDisk overlays the pinned CHR raw image.
func PrepareCHRDisk(root, work string) (string, error) {
	_, imgPath, err := EnsureNamed(root, "chr")
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(work, 0755); err != nil {
		return "", err
	}
	overlay := OverlayPath(work, "chr")
	if err := MakeOverlay(imgPath, overlay); err != nil {
		return "", err
	}
	return overlay, nil
}

// ApplyLinuxSSH copies artifacts and runs the apply wrapper over SSH.
func ApplyLinuxSSH(t SSHTarget, artDir string) error {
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
	out, err := SSH(t, "sudo sh /tmp/gfw/gfw.apply.sh")
	if err != nil {
		return fmt.Errorf("linux apply: %w\n%s", err, out)
	}
	return nil
}

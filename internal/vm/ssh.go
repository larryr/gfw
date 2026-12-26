package vm

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// SSHTarget is how the host reaches a guest.
type SSHTarget struct {
	User     string
	Host     string
	Port     int
	Key      string
	Password string
	NetNS    string
}

func (t SSHTarget) args(extra ...string) []string {
	port := t.Port
	if port == 0 {
		port = 22
	}
	args := []string{
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
		"-o", "ConnectTimeout=5",
		"-o", "ServerAliveInterval=5",
		"-o", "ServerAliveCountMax=3",
		"-o", "IdentitiesOnly=yes",
		"-o", "RequestTTY=no",
		"-n",
		"-p", fmt.Sprintf("%d", port),
	}
	if t.Key != "" {
		args = append(args, "-i", t.Key, "-o", "PreferredAuthentications=publickey", "-o", "BatchMode=yes")
	} else {
		args = append(args, "-o", "PreferredAuthentications=password",
			"-o", "PubkeyAuthentication=no",
			"-o", "BatchMode=no")
	}
	args = append(args, extra...)
	args = append(args, t.User+"@"+t.Host)
	return args
}

func (t SSHTarget) command(bin string, args []string) *exec.Cmd {
	var cmd *exec.Cmd
	if t.Password != "" {
		ask, err := writeAskPass(t.Password)
		if err == nil {
			wrapper := []string{bin}
			wrapper = append(wrapper, args...)
			cmd = exec.Command(wrapper[0], wrapper[1:]...)
			cmd.Env = append(os.Environ(),
				"SSH_ASKPASS="+ask,
				"SSH_ASKPASS_REQUIRE=force",
				"DISPLAY=gfw-lab:0",
			)
		}
	}
	if cmd == nil {
		cmd = exec.Command(bin, args...)
	}
	if t.NetNS != "" {
		if os.Geteuid() == 0 {
			all := append([]string{"netns", "exec", t.NetNS, cmd.Path}, cmd.Args[1:]...)
			ncmd := exec.Command("ip", all...)
			ncmd.Env = cmd.Env
			return ncmd
		}
		all := append([]string{"-n", "-E", "ip", "netns", "exec", t.NetNS, cmd.Path}, cmd.Args[1:]...)
		ncmd := exec.Command("sudo", all...)
		ncmd.Env = cmd.Env
		return ncmd
	}
	return cmd
}

func writeAskPass(password string) (string, error) {
	dir, err := os.MkdirTemp("", "gfw-askpass-")
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "askpass.sh")
	body := "#!/bin/sh\nprintf '%s\\n' " + shellQuote(password) + "\n"
	if err := os.WriteFile(path, []byte(body), 0700); err != nil {
		return "", err
	}
	return path, nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

// SSH runs a remote command.
func SSH(t SSHTarget, remote string) (string, error) {
	args := t.args()
	args = append(args, remote)
	cmd := t.command("ssh", args)
	out, err := runTimeout(cmd, 90*time.Second)
	if err != nil {
		return string(out), fmt.Errorf("ssh %s@%s: %w\n%s", t.User, t.Host, err, out)
	}
	return string(out), nil
}

func runTimeout(cmd *exec.Cmd, d time.Duration) ([]byte, error) {
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return buf.Bytes(), err
	case <-time.After(d):
		_ = cmd.Process.Kill()
		<-done
		return buf.Bytes(), fmt.Errorf("timed out after %s", d)
	}
}

// SCPTo copies a local file to the guest.
func SCPTo(t SSHTarget, local, remote string) error {
	port := t.Port
	if port == 0 {
		port = 22
	}
	args := []string{
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
		"-P", fmt.Sprintf("%d", port),
	}
	if t.Key != "" {
		args = append(args, "-i", t.Key, "-o", "BatchMode=yes")
	} else {
		args = append(args, "-o", "BatchMode=no", "-o", "PreferredAuthentications=password", "-o", "PubkeyAuthentication=no")
	}
	args = append(args, local, t.User+"@"+t.Host+":"+remote)
	cmd := t.command("scp", args)
	out, err := runTimeout(cmd, 90*time.Second)
	if err != nil {
		return fmt.Errorf("scp: %w\n%s", err, out)
	}
	return nil
}

func (t SSHTarget) probeCmd() string {
	if t.User == SSHUserCHR || t.Password != "" {
		return `:put gfw-ok`
	}
	return "true"
}

// WaitSSH polls until SSH accepts a command or timeout.
func WaitSSH(t SSHTarget, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var last error
	for time.Now().Before(deadline) {
		if _, err := SSH(t, t.probeCmd()); err == nil {
			return nil
		} else {
			last = err
		}
		time.Sleep(2 * time.Second)
	}
	if last == nil {
		last = fmt.Errorf("timeout")
	}
	return fmt.Errorf("ssh not ready after %s: %w", timeout, last)
}

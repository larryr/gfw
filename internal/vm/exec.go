package vm

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// LookPath finds a binary, including /usr/sbin.
func LookPath(name string) (string, error) {
	if p, err := exec.LookPath(name); err == nil {
		return p, nil
	}
	for _, dir := range []string{"/usr/sbin", "/sbin", "/usr/bin"} {
		p := dir + "/" + name
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("%s not found", name)
}

// Run executes a command and returns combined output.
func Run(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	out := buf.String()
	if err != nil {
		return out, fmt.Errorf("%s %s: %w\n%s", name, strings.Join(args, " "), err, out)
	}
	return out, nil
}

// Sudo runs name as root when needed.
func Sudo(name string, args ...string) (string, error) {
	bin, err := LookPath(name)
	if err != nil {
		bin = name
	}
	if os.Geteuid() == 0 {
		return Run(bin, args...)
	}
	all := append([]string{"-n", bin}, args...)
	return Run("sudo", all...)
}

// Netns runs a command inside a network namespace.
func Netns(ns, name string, args ...string) (string, error) {
	bin, err := LookPath(name)
	if err != nil {
		bin = name
	}
	all := append([]string{"netns", "exec", ns, bin}, args...)
	return Sudo("ip", all...)
}

// HaveSudo reports whether passwordless sudo or root is available.
func HaveSudo() bool {
	if os.Geteuid() == 0 {
		return true
	}
	_, err := Run("sudo", "-n", "true")
	return err == nil
}

// SkipNetReason is non-empty when netns labs cannot run.
func SkipNetReason() string {
	if _, err := LookPath("ip"); err != nil {
		return "ip (iproute2) not found"
	}
	if _, err := LookPath("nft"); err != nil {
		return "nft (nftables) not found"
	}
	if !HaveSudo() {
		return "need root or passwordless sudo for netns/nft labs"
	}
	return ""
}

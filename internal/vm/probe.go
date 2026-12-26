package vm

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"
)

// ProbeResult is allow vs deny from a peer namespace.
type ProbeResult struct {
	OK      bool
	Timeout bool
	Err     string
	Detail  string
}

// Ping sends ICMP echo from ns to dst.
func Ping(ns, dst string, ipv6 bool, timeout time.Duration) ProbeResult {
	bin := "ping"
	args := []string{"-c", "1", "-W", fmt.Sprintf("%d", int(timeout.Seconds()))}
	if ipv6 {
		args = append([]string{"-6"}, args...)
	}
	args = append(args, dst)
	out, err := Netns(ns, bin, args...)
	if err != nil {
		return ProbeResult{OK: false, Timeout: strings.Contains(out, "100% packet loss") || strings.Contains(err.Error(), "timeout"), Err: err.Error(), Detail: out}
	}
	return ProbeResult{OK: true, Detail: out}
}

// TCPConnect tries a TCP handshake from ns.
func TCPConnect(ns, addr string, timeout time.Duration) ProbeResult {
	// Use a tiny Python probe so the connection originates in the namespace.
	fam := "socket.AF_INET"
	if isIPv6Addr(addr) {
		fam = "socket.AF_INET6"
	}
	py := fmt.Sprintf(`
import socket,sys
s=socket.socket(%s, socket.SOCK_STREAM)
s.settimeout(%f)
try:
    s.connect(%s)
    print("ok")
except Exception as e:
    print(type(e).__name__+":"+str(e))
    sys.exit(2)
`, fam, timeout.Seconds(), pyAddr(addr))
	out, err := Netns(ns, "python3", "-c", py)
	out = strings.TrimSpace(out)
	if err == nil && strings.Contains(out, "ok") {
		return ProbeResult{OK: true, Detail: out}
	}
	to := strings.Contains(strings.ToLower(out), "timed out") || strings.Contains(out, "TimeoutError")
	return ProbeResult{OK: false, Timeout: to, Err: errString(err), Detail: out}
}

func pyAddr(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Sprintf("(%q, 0)", addr)
	}
	return fmt.Sprintf("(%q, %s)", host, port)
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// StartTCPServer listens in ns and writes the peer address of the first client.
func StartTCPServer(ns, listen string, hold time.Duration) (*exec.Cmd, string, error) {
	logf, err := os.CreateTemp("", "gfw-peer-*.log")
	if err != nil {
		return nil, "", err
	}
	logPath := logf.Name()
	fam := "socket.AF_INET"
	if isIPv6Addr(listen) {
		fam = "socket.AF_INET6"
	}
	py := fmt.Sprintf(`
import socket,sys
s=socket.socket(%s, socket.SOCK_STREAM)
s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
s.bind(%s)
s.listen(5)
s.settimeout(%f)
print("ready", flush=True)
try:
    c,a=s.accept()
    print("peer="+a[0], flush=True)
    c.recv(16)
    c.sendall(b"gfw")
    c.close()
except Exception as e:
    print("err="+str(e), flush=True)
`, fam, pyAddr(listen), hold.Seconds())
	bin, err := LookPath("python3")
	if err != nil {
		_ = logf.Close()
		return nil, "", err
	}
	var cmd *exec.Cmd
	if os.Geteuid() == 0 {
		cmd = exec.Command("ip", "netns", "exec", ns, bin, "-c", py)
	} else {
		cmd = exec.Command("sudo", "-n", "ip", "netns", "exec", ns, bin, "-c", py)
	}
	cmd.Stdout = logf
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf
	if err := cmd.Start(); err != nil {
		_ = logf.Close()
		return nil, "", err
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		_ = logf.Sync()
		b, _ := os.ReadFile(logPath)
		if strings.Contains(string(b), "ready") {
			return cmd, logPath, nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	_ = logf.Close()
	return nil, logPath, fmt.Errorf("tcp server in %s did not become ready: %s", ns, bytes.TrimSpace(errBuf.Bytes()))
}

// UDPEcho sends a datagram from ns and reports whether a reply arrived.
func UDPEcho(ns, addr string, timeout time.Duration) ProbeResult {
	fam := "socket.AF_INET"
	if isIPv6Addr(addr) {
		fam = "socket.AF_INET6"
	}
	py := fmt.Sprintf(`
import socket,sys
s=socket.socket(%s, socket.SOCK_DGRAM)
s.settimeout(%f)
try:
    s.sendto(b"gfw", %s)
    data,a=s.recvfrom(64)
    print("ok")
except Exception as e:
    print(type(e).__name__+":"+str(e))
    sys.exit(2)
`, fam, timeout.Seconds(), pyAddr(addr))
	out, err := Netns(ns, "python3", "-c", py)
	out = strings.TrimSpace(out)
	if err == nil && strings.Contains(out, "ok") {
		return ProbeResult{OK: true, Detail: out}
	}
	to := strings.Contains(strings.ToLower(out), "timed out") || strings.Contains(out, "TimeoutError")
	return ProbeResult{OK: false, Timeout: to, Err: errString(err), Detail: out}
}

// StartUDPServer listens in ns and echoes datagrams.
func StartUDPServer(ns, listen string, hold time.Duration) (*exec.Cmd, string, error) {
	logf, err := os.CreateTemp("", "gfw-udp-*.log")
	if err != nil {
		return nil, "", err
	}
	logPath := logf.Name()
	fam := "socket.AF_INET"
	if isIPv6Addr(listen) {
		fam = "socket.AF_INET6"
	}
	py := fmt.Sprintf(`
import socket,sys
s=socket.socket(%s, socket.SOCK_DGRAM)
s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
s.bind(%s)
s.settimeout(%f)
print("ready", flush=True)
try:
    data,a=s.recvfrom(64)
    print("peer="+a[0], flush=True)
    s.sendto(b"gfw", a)
except Exception as e:
    print("err="+str(e), flush=True)
`, fam, pyAddr(listen), hold.Seconds())
	bin, err := LookPath("python3")
	if err != nil {
		_ = logf.Close()
		return nil, "", err
	}
	var cmd *exec.Cmd
	if os.Geteuid() == 0 {
		cmd = exec.Command("ip", "netns", "exec", ns, bin, "-c", py)
	} else {
		cmd = exec.Command("sudo", "-n", "ip", "netns", "exec", ns, bin, "-c", py)
	}
	cmd.Stdout = logf
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf
	if err := cmd.Start(); err != nil {
		_ = logf.Close()
		return nil, "", err
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		_ = logf.Sync()
		b, _ := os.ReadFile(logPath)
		if strings.Contains(string(b), "ready") {
			return cmd, logPath, nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	_ = logf.Close()
	return nil, logPath, fmt.Errorf("udp server in %s did not become ready: %s", ns, bytes.TrimSpace(errBuf.Bytes()))
}

func isIPv6Addr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = strings.Trim(addr, "[]")
	}
	return strings.Contains(host, ":")
}

// WaitPeer reads peer= from a StartTCPServer log.
func WaitPeer(logPath string, timeout time.Duration) (string, error) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		b, _ := os.ReadFile(logPath)
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "peer=") {
				return strings.TrimPrefix(line, "peer="), nil
			}
			if strings.HasPrefix(line, "err=") {
				return "", fmt.Errorf("%s", line)
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	return "", fmt.Errorf("no peer recorded in %s", logPath)
}

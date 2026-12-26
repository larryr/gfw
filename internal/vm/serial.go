package vm

import (
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"time"
)

// Serial is a QEMU unix-socket console.
type Serial struct {
	conn net.Conn
	log  *os.File
	buf  []byte
}

// DialSerial waits for the QEMU serial socket and opens the log.
func DialSerial(sock, logPath string, timeout time.Duration) (*Serial, error) {
	deadline := time.Now().Add(timeout)
	var conn net.Conn
	var err error
	for time.Now().Before(deadline) {
		conn, err = net.Dial("unix", sock)
		if err == nil {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if conn == nil {
		return nil, fmt.Errorf("serial socket %s: %w", sock, err)
	}
	var log *os.File
	if logPath != "" {
		log, err = os.Create(logPath)
		if err != nil {
			conn.Close()
			return nil, err
		}
	}
	s := &Serial{conn: conn, log: log}
	go s.pump()
	return s, nil
}

func (s *Serial) pump() {
	tmp := make([]byte, 1024)
	for {
		_ = s.conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		n, err := s.conn.Read(tmp)
		if n > 0 {
			s.buf = append(s.buf, tmp[:n]...)
			if s.log != nil {
				_, _ = s.log.Write(tmp[:n])
			}
		}
		if err != nil && !isTimeout(err) && err != io.EOF {
			return
		}
		if err == io.EOF {
			return
		}
	}
}

func isTimeout(err error) bool {
	if err == nil {
		return false
	}
	ne, ok := err.(net.Error)
	return ok && ne.Timeout()
}

// Snapshot returns console bytes so far.
func (s *Serial) Snapshot() string {
	return string(s.buf)
}

// WaitFor waits until the console contains needle.
func (s *Serial) WaitFor(needle string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if strings.Contains(s.Snapshot(), needle) {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("serial timeout waiting for %q; last:\n%s", needle, tail(s.Snapshot(), 1500))
}

// Send writes raw bytes to the console.
func (s *Serial) Send(p string) error {
	_, err := io.WriteString(s.conn, p)
	return err
}

// Close releases the console.
func (s *Serial) Close() error {
	if s.log != nil {
		_ = s.log.Close()
	}
	if s.conn != nil {
		return s.conn.Close()
	}
	return nil
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}

package vm

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SplitIPBatch separates gfw.ip into ip -batch (links/IPv4) and ip -6 -batch lines.
// iproute2 batch mode rejects a leading -6 on each line.
func SplitIPBatch(src string) (v4, v6 string) {
	var b4, b6 strings.Builder
	sc := bufio.NewScanner(strings.NewReader(src))
	for sc.Scan() {
		line := sc.Text()
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "-6 ") || trim == "-6" {
			b6.WriteString(strings.TrimSpace(strings.TrimPrefix(trim, "-6")))
			b6.WriteByte('\n')
			continue
		}
		b4.WriteString(line)
		b4.WriteByte('\n')
	}
	return b4.String(), b6.String()
}

// ApplyIPFile runs gfw.ip through ip -batch / ip -6 -batch using runner.
// runner(name, args...) executes a command (host or netns).
func ApplyIPFile(path string, runner func(name string, args ...string) (string, error)) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	v4, v6 := SplitIPBatch(string(raw))
	dir := filepath.Dir(path)
	p4 := filepath.Join(dir, "gfw.ip.batch4")
	p6 := filepath.Join(dir, "gfw.ip.batch6")
	if err := os.WriteFile(p4, []byte(v4), 0644); err != nil {
		return err
	}
	if _, err := runner("ip", "-batch", p4); err != nil {
		return err
	}
	if strings.TrimSpace(v6) == "" {
		return nil
	}
	if err := os.WriteFile(p6, []byte(v6), 0644); err != nil {
		return err
	}
	if _, err := runner("ip", "-6", "-batch", p6); err != nil {
		return fmt.Errorf("ipv6 batch: %w", err)
	}
	return nil
}

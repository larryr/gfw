package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestVersionAndLearn(t *testing.T) {
	if run([]string{"version"}) != 0 {
		t.Fatal("version")
	}
	if run([]string{"learn"}) != 0 {
		t.Fatal("learn")
	}
	if run([]string{"learn", "grammar", "--json"}) != 0 {
		t.Fatal("learn json")
	}
	if run([]string{"check", "-h"}) != 0 {
		t.Fatal("check -h")
	}
}

func TestCheckMinimal(t *testing.T) {
	root := repoRoot(t)
	code := run([]string{"check", filepath.Join(root, "testdata/v2/minimal.gfw")})
	if code != 0 {
		t.Fatalf("check exit %d", code)
	}
}

func TestCheckJSONSchema(t *testing.T) {
	root := repoRoot(t)
	// capture via subprocess so we see real stdout
	bin := build(t)
	cmd := exec.Command(bin, "check", "--json", filepath.Join(root, "testdata/v2/minimal.gfw"))
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v %s", err, out)
	}
	var obj map[string]any
	if err := json.Unmarshal(out, &obj); err != nil {
		t.Fatal(err)
	}
	if obj["schema"] != "gfw.check.v1" {
		t.Fatalf("%v", obj)
	}
}

func TestSyntaxExit(t *testing.T) {
	root := repoRoot(t)
	code := run([]string{"check", filepath.Join(root, "testdata/neg/empty.gfw")})
	if code != 2 {
		t.Fatalf("want exit 2, got %d", code)
	}
}

func TestSemanticExit(t *testing.T) {
	root := repoRoot(t)
	code := run([]string{"check", filepath.Join(root, "testdata/neg/unknown.gfw")})
	if code != 3 {
		t.Fatalf("want exit 3, got %d", code)
	}
}

func TestNo2020Flag(t *testing.T) {
	code := run([]string{"check", "--syntax=2020", "x.gfw"})
	if code != 1 {
		t.Fatalf("unknown flag should be usage, got %d", code)
	}
}

func TestCompileIR(t *testing.T) {
	root := repoRoot(t)
	code := run([]string{"compile", "--emit=ir", filepath.Join(root, "testdata/v2/minimal.gfw")})
	if code != 0 {
		t.Fatalf("emit ir %d", code)
	}
}

func TestCompileTargetLinux(t *testing.T) {
	root := repoRoot(t)
	code := run([]string{"compile", "--target", "linux", filepath.Join(root, "testdata/v2/minimal.gfw")})
	if code != 0 {
		t.Fatalf("want exit 0, got %d", code)
	}
}

func TestCompileTargetMikroTik(t *testing.T) {
	root := repoRoot(t)
	bin := build(t)
	cmd := exec.Command(bin, "compile", "--target", "mikrotik", filepath.Join(root, "testdata/v2/minimal.gfw"))
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("mikrotik compile: %v", err)
	}
	if !bytes.Contains(out, []byte("/ip firewall filter")) {
		t.Fatalf("expected rsc filter, got %s", out)
	}
	if !bytes.Contains(out, []byte(`comment="gfw:`)) {
		t.Fatalf("expected gfw tags")
	}
}

func TestCompileJSONManifest(t *testing.T) {
	root := repoRoot(t)
	bin := build(t)
	cmd := exec.Command(bin, "compile", "--json", "--target", "linux", filepath.Join(root, "testdata/v2/minimal.gfw"))
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v %s", err, out)
	}
	var obj map[string]any
	if err := json.Unmarshal(out, &obj); err != nil {
		t.Fatal(err)
	}
	if obj["schema"] != "gfw.compile.v1" || obj["ok"] != true {
		t.Fatalf("%v", obj)
	}
}

func TestCompileIPv6NATUnsupported(t *testing.T) {
	root := repoRoot(t)
	code := run([]string{"compile", "--target", "linux", filepath.Join(root, "testdata/v2/dualstack.gfw")})
	if code != 4 {
		t.Fatalf("dualstack IPv6 masq should exit 4, got %d", code)
	}
}

func TestExplain(t *testing.T) {
	root := repoRoot(t)
	code := run([]string{"explain", filepath.Join(root, "testdata/v2/minimal.gfw"),
		"--src", "10.0.0.20", "--dst", "1.1.1.1", "--proto", "tcp", "--dport", "443", "--iif", "lan"})
	if code != 0 {
		t.Fatalf("explain %d", code)
	}
	bin := build(t)
	cmd := exec.Command(bin, "explain", filepath.Join(root, "testdata/v2/minimal.gfw"),
		"--src", "10.0.0.20", "--dst", "1.1.1.1", "--proto", "tcp", "--dport", "443", "--iif", "lan")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(out, []byte("verdict: accept")) {
		t.Fatalf("expected accept, got %s", out)
	}
}

func TestCheckTimeoutNoPrompt(t *testing.T) {
	root := repoRoot(t)
	done := make(chan int, 1)
	go func() { done <- run([]string{"check", filepath.Join(root, "testdata/v2/minimal.gfw")}) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("check blocked; possible prompt")
	}
}

func TestGoldenIR(t *testing.T) {
	root := repoRoot(t)
	bin := build(t)
	cmd := exec.Command(bin, "compile", "--emit=ir", filepath.Join(root, "testdata/v2/minimal.gfw"))
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	gold := filepath.Join(root, "testdata/golden/minimal.ir")
	_ = os.MkdirAll(filepath.Dir(gold), 0755)
	if _, err := os.Stat(gold); err != nil || os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(gold, out, 0644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(gold)
	if err != nil {
		t.Fatalf("missing golden %s (run UPDATE_GOLDEN=1): %v", gold, err)
	}
	if !bytes.Equal(bytes.TrimSpace(want), bytes.TrimSpace(out)) {
		t.Fatalf("golden mismatch\nwant:\n%s\ngot:\n%s", want, out)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	// cmd/gfw
	return filepath.Clean(filepath.Join(wd, "../.."))
}

func build(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "gfw")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(repoRoot(t), "cmd/gfw")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	return bin
}

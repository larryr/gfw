package mikrotik

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"larryr/gfw/internal/backend"
	"larryr/gfw/internal/check"
	"larryr/gfw/internal/ir"
	"larryr/gfw/internal/sema"
	"larryr/gfw/internal/syntax"
)

func TestROSGoldens(t *testing.T) {
	root := repoRoot(t)
	for _, name := range []string{"dualstack", "ipv6", "nat", "ignore"} {
		t.Run(name, func(t *testing.T) {
			p := mustPolicy(t, filepath.Join(root, "testdata/backend", name+".gfw"))
			arts, diags := Target{}.Lower(p)
			if diags.HasErrors() {
				t.Fatal(diags)
			}
			if len(arts) != 1 || arts[0].Name != "gfw.rsc" {
				t.Fatalf("arts %v", arts)
			}
			rsc := arts[0].Content
			gold := filepath.Join(root, "testdata/golden/mikrotik", name+".rsc")
			compareGolden(t, gold, rsc)
			if extra := CheckRSC(string(rsc)); extra.HasErrors() {
				t.Fatal(extra)
			}
			if !bytes.Contains(rsc, []byte(`comment~"^gfw:"`)) {
				t.Fatal("missing remove pass")
			}
			if !bytes.Contains(rsc, []byte(`comment="gfw:`)) {
				t.Fatal("missing gfw tags")
			}
			if !bytes.Contains(rsc, []byte(".gfw:")) {
				t.Fatal("missing source attribution")
			}
			if name == "dualstack" {
				if !bytes.Contains(rsc, []byte("dst-port=1792")) {
					t.Fatal("native routeros passthrough missing")
				}
				if !DualStack(string(rsc)) {
					t.Fatal("dual-stack rsc missing /ipv6 firewall")
				}
				if !bytes.Contains(rsc, []byte("/interface vlan")) {
					t.Fatal("VLAN missing")
				}
				if !bytes.Contains(rsc, []byte("/ipv6 route")) || !bytes.Contains(rsc, []byte("/ip route")) {
					t.Fatal("routes missing")
				}
				if !bytes.Contains(rsc, []byte("dst-port=80-90")) && !bytes.Contains(rsc, []byte("80-90")) {
					t.Fatal("port range missing")
				}
			}
			if name == "nat" {
				if !bytes.Contains(rsc, []byte("action=masquerade")) || !bytes.Contains(rsc, []byte("action=dst-nat")) || !bytes.Contains(rsc, []byte("action=src-nat")) {
					t.Fatal("NAT missing")
				}
				if !bytes.Contains(rsc, []byte(`comment="gfw:default"`)) {
					t.Fatal("default missing")
				}
			}
			if name == "ipv6" {
				if !bytes.Contains(rsc, []byte("/ipv6 firewall filter")) {
					t.Fatal("ipv6 filter missing")
				}
			}
		})
	}
}

func TestIPv6NATUnsupported(t *testing.T) {
	root := repoRoot(t)
	p := mustPolicy(t, filepath.Join(root, "testdata/backend/ipv6nat.gfw"))
	_, diags := Target{}.Lower(p)
	found := false
	for _, d := range diags {
		if d.Code == "E-TGT-UNSUP" {
			found = true
		}
	}
	if !found {
		t.Fatalf("want E-TGT-UNSUP, got %v", diags)
	}
}

func TestMatrixLinuxROS(t *testing.T) {
	m := backend.Matrix()
	if len(m) < 10 {
		t.Fatal("matrix too small")
	}
	for _, f := range m {
		if f.Name == "IPv6 NAT / NPTv6" && (f.Linux != backend.CapNo || f.ROS != backend.CapNo) {
			t.Fatalf("IPv6 NAT must stay no in Branch 3: %+v", f)
		}
	}
}

func mustPolicy(t *testing.T, path string) *ir.Policy {
	t.Helper()
	f, d := syntax.ParseFile(path)
	if d.HasErrors() {
		t.Fatalf("parse %s: %v", path, d)
	}
	r := sema.Analyze(f)
	if r.Diags.HasErrors() {
		t.Fatalf("sema %s: %v", path, r.Diags)
	}
	if chk := check.Run(r.Policy); chk.HasErrors() {
		t.Fatalf("check %s: %v", path, chk)
	}
	return r.Policy
}

func compareGolden(t *testing.T, path string, got []byte) {
	t.Helper()
	_ = os.MkdirAll(filepath.Dir(path), 0755)
	if _, err := os.Stat(path); err != nil || os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(path, got, 0644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("missing golden %s: %v", path, err)
	}
	if !bytes.Equal(bytes.TrimSpace(want), bytes.TrimSpace(got)) {
		t.Fatalf("golden mismatch %s\nwant:\n%s\ngot:\n%s", path, want, got)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(wd, "../../.."))
}

func TestRSCCheckerRejectsEmpty(t *testing.T) {
	if !CheckRSC("").HasErrors() {
		t.Fatal("empty rsc should fail")
	}
	_ = strings.Contains
}

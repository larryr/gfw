package linux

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

func TestLinuxGoldensAndNFT(t *testing.T) {
	root := repoRoot(t)
	cases := []string{"dualstack", "ipv6", "nat", "ignore"}
	nftRan := 0
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			arts := lowerFile(t, filepath.Join(root, "testdata/backend", name+".gfw"))
			for _, a := range arts {
				gold := filepath.Join(root, "testdata/golden/linux", name+"."+strings.TrimPrefix(a.Name, "gfw."))
				compareGolden(t, gold, a.Content)
			}
			nft := artifactBytes(arts, "gfw.nft")
			if !bytes.Contains(nft, []byte("table inet gfw_filter")) {
				t.Fatal("missing inet filter table")
			}
			if !bytes.Contains(nft, []byte("destroy table inet gfw_filter")) {
				t.Fatal("missing destroy/recreate")
			}
			if !bytes.Contains(nft, []byte(".gfw:")) {
				t.Fatal("missing file:line attribution")
			}
			runNFTCheck(t, nft)
			nftRan++
			ip := artifactBytes(arts, "gfw.ip")
			sys := artifactBytes(arts, "gfw.sysctl")
			if name == "dualstack" {
				if !bytes.Contains(nft, []byte("dport 1792 accept")) {
					t.Fatal("native linux passthrough missing")
				}
				if !bytes.Contains(ip, []byte("type vlan id 10")) {
					t.Fatal("VLAN missing from gfw.ip")
				}
				if !bytes.Contains(ip, []byte("-6 route replace")) {
					t.Fatal("IPv6 route missing")
				}
				if !bytes.Contains(nft, []byte("meta nfproto ipv6")) {
					t.Fatal("dual-stack nft missing IPv6 matches")
				}
				if !bytes.Contains(nft, []byte("80-90")) || !bytes.Contains(nft, []byte("8000-8010")) {
					t.Fatal("port ranges/lists missing")
				}
			}
			if name == "nat" {
				if !bytes.Contains(nft, []byte("masquerade")) || !bytes.Contains(nft, []byte("dnat to")) || !bytes.Contains(nft, []byte("snat to")) {
					t.Fatal("NAT statements missing")
				}
				if !bytes.Contains(nft, []byte("reject")) {
					t.Fatal("default reject missing")
				}
			}
			if name == "ignore" {
				if !bytes.Contains(nft, []byte("ignore dummy")) {
					t.Fatal("ignore interface missing")
				}
			}
			if !bytes.Contains(sys, []byte("net.ipv4.ip_forward=")) {
				t.Fatal("sysctl missing")
			}
			for _, a := range arts {
				if a.Name == "gfw.tc" {
					t.Fatal("tc should be absent")
				}
			}
		})
	}
	t.Logf("nft -c -f ran for %d linux goldens", nftRan)
}

func TestIPv6NATUnsupported(t *testing.T) {
	root := repoRoot(t)
	p := mustPolicy(t, filepath.Join(root, "testdata/backend/ipv6nat.gfw"))
	_, diags := Target{}.Lower(p)
	if !diags.HasErrors() {
		t.Fatal("expected E-TGT-UNSUP")
	}
	found := false
	for _, d := range diags {
		if d.Code == "E-TGT-UNSUP" {
			found = true
		}
	}
	if !found {
		t.Fatalf("diags %v", diags)
	}
}

func TestHeaderHashChanges(t *testing.T) {
	root := repoRoot(t)
	a := lowerFile(t, filepath.Join(root, "testdata/v2/minimal.gfw"))
	b := lowerFile(t, filepath.Join(root, "testdata/backend/nat.gfw"))
	ha := string(artifactBytes(a, "gfw.nft"))
	hb := string(artifactBytes(b, "gfw.nft"))
	if strings.SplitN(ha, "\n", 2)[0] == strings.SplitN(hb, "\n", 2)[0] {
		t.Fatal("header hash should change with policy")
	}
}

func lowerFile(t *testing.T, path string) []backend.Artifact {
	t.Helper()
	p := mustPolicy(t, path)
	arts, diags := Target{}.Lower(p)
	if diags.HasErrors() {
		t.Fatalf("lower %s: %v", path, diags)
	}
	return arts
}

func artifactBytes(arts []backend.Artifact, name string) []byte {
	for _, a := range arts {
		if a.Name == name {
			return a.Content
		}
	}
	return nil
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

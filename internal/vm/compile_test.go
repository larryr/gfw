package vm

import (
	"path/filepath"
	"strings"
	"testing"

	"larryr/gfw/internal/backend"
	"larryr/gfw/internal/diag"
)

func TestCompileLabPolicies(t *testing.T) {
	root := repoRoot(t)
	linux, err := CompilePolicy(filepath.Join(root, "testdata/vm/linux-lab.gfw"), "linux")
	if err != nil {
		t.Fatal(err)
	}
	if artifactBytes(linux.Artifacts, "gfw.nft") == nil || artifactBytes(linux.Artifacts, "gfw.ip") == nil {
		t.Fatal("linux artifacts missing")
	}
	nft := string(artifactBytes(linux.Artifacts, "gfw.nft"))
	if !strings.Contains(nft, "masquerade") || !strings.Contains(nft, "dnat to") {
		t.Fatal("lab policy must emit masquerade and DNAT")
	}
	chr, err := CompilePolicy(filepath.Join(root, "testdata/vm/mikrotik-lab.gfw"), "mikrotik")
	if err != nil {
		t.Fatal(err)
	}
	rsc := string(artifactBytes(chr.Artifacts, "gfw.rsc"))
	if !strings.Contains(rsc, "interface=ether3") || !strings.Contains(rsc, "/ipv6 firewall filter") {
		t.Fatalf("chr rsc unexpected:\n%s", rsc)
	}
}

func TestLockoutPolicyFailsCheck(t *testing.T) {
	root := repoRoot(t)
	locked, diags, err := CheckLockout(filepath.Join(root, "testdata/vm/lockout.gfw"))
	if err != nil {
		t.Fatal(err)
	}
	if !locked {
		t.Fatalf("expected E-SEM-LOCKOUT, got %v", diags)
	}
	found := false
	for _, d := range diags {
		if d.Code == diag.ESemLockout {
			found = true
		}
	}
	if !found {
		t.Fatal("missing lockout code")
	}
}

func artifactBytes(arts []backend.Artifact, name string) []byte {
	for _, a := range arts {
		if a.Name == name {
			return a.Content
		}
	}
	return nil
}

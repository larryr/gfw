package linux

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMinimalNFTCheck(t *testing.T) {
	root := repoRoot(t)
	arts := lowerFile(t, filepath.Join(root, "testdata/v2/minimal.gfw"))
	nft := artifactBytes(arts, "gfw.nft")
	if !strings.Contains(string(nft), "table inet gfw_filter") {
		t.Fatal("missing inet table")
	}
	if !strings.Contains(string(nft), "destroy table inet gfw_filter") {
		t.Fatal("missing destroy")
	}
	if !strings.Contains(string(nft), "masquerade") {
		t.Fatal("missing masquerade")
	}
	runNFTCheck(t, nft)
}

func runNFTCheck(t *testing.T, nft []byte) {
	t.Helper()
	bin, err := exec.LookPath("nft")
	if err != nil {
		t.Skip("nft not installed")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "gfw.nft")
	if err := os.WriteFile(path, nft, 0644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "-c", "-f", path)
	out, err := cmd.CombinedOutput()
	if err != nil && strings.Contains(string(out), "Operation not permitted") {
		cmd = exec.Command("sudo", bin, "-c", "-f", path)
		out, err = cmd.CombinedOutput()
	}
	if err != nil {
		t.Fatalf("nft -c -f failed: %v\n%s\n--- ruleset ---\n%s", err, out, nft)
	}
	t.Logf("nft -c -f passed")
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(wd, "../../.."))
}

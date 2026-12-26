package vm

import (
	"path/filepath"
	"testing"
)

func TestScenarioPoliciesCompile(t *testing.T) {
	root := repoRoot(t)
	cases := []struct{ path, target string }{
		{"examples/01-home-lab/home-router.gfw", "linux"},
		{"examples/01-home-lab/home-router-chr.gfw", "mikrotik"},
		{"examples/03-smb-multi-branch/hq-router.gfw", "linux"},
		{"examples/03-smb-multi-branch/branch-a-router-chr.gfw", "mikrotik"},
		{"examples/04-cloud-hybrid/onprem-gw.gfw", "linux"},
		{"examples/04-cloud-hybrid/cloud-edge.gfw", "linux"},
	}
	for _, c := range cases {
		if _, err := CompilePolicy(filepath.Join(root, c.path), c.target); err != nil {
			t.Fatalf("%s %s: %v", c.path, c.target, err)
		}
	}
}

func TestHomeFabricShape(t *testing.T) {
	f := HomeFabric()
	if len(f.Bridges) != 5 || len(f.Taps) != 5 || len(f.Endpoints) != 5 {
		t.Fatalf("home fabric %+v", f)
	}
	if len(HomeLinuxNICs()) != 6 || len(HomeCHRNICs()) != 5 {
		t.Fatal("home NIC counts")
	}
}

func TestBranchAndCloudFabrics(t *testing.T) {
	b := BranchFabric()
	if len(b.Taps) != 9 {
		t.Fatalf("branch taps %d", len(b.Taps))
	}
	c := CloudFabric()
	if len(c.Taps) != 9 {
		t.Fatalf("cloud taps %d", len(c.Taps))
	}
}

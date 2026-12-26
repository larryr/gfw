//go:build vm || qemu

package vm

import (
	"path/filepath"
	"testing"
)

func TestP08LockoutRefused(t *testing.T) {
	root := e2eRoot(t)
	locked, diags, err := CheckLockout(filepath.Join(root, "testdata/vm/lockout.gfw"))
	if err != nil {
		t.Fatal(err)
	}
	if !locked {
		t.Fatalf("P-08: lockout policy must fail check: %v", diags)
	}
	_, err = CompilePolicy(filepath.Join(root, "testdata/vm/lockout.gfw"), "linux")
	if err == nil {
		t.Fatal("P-08: runner must refuse a lockout policy")
	}
}

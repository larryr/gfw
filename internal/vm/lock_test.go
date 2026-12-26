package vm

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadLockRepo(t *testing.T) {
	root := repoRoot(t)
	imgs, err := LoadLock(filepath.Join(root, "testdata/vm/images.lock"))
	if err != nil {
		t.Fatal(err)
	}
	linux, err := FindImage(imgs, "linux")
	if err != nil {
		t.Fatal(err)
	}
	if linux.Version != "20261215" || linux.Filename == "" || linux.URL == "" {
		t.Fatalf("linux pin: %+v", linux)
	}
	chr, err := FindImage(imgs, "chr")
	if err != nil {
		t.Fatal(err)
	}
	if chr.Version != "7.25.3" || chr.InnerFile == "" || chr.InnerSHA == "" {
		t.Fatalf("chr pin: %+v", chr)
	}
}

func TestLoadLockRejectsShortHash(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "images.lock")
	if err := os.WriteFile(path, []byte("linux 1 deadbeef http://x file.img\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadLock(path); err == nil {
		t.Fatal("expected short hash error")
	}
}

func TestVerifyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "blob")
	if err := os.WriteFile(path, []byte("gfw"), 0644); err != nil {
		t.Fatal(err)
	}
	sum, err := FileSHA256(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyFile(path, sum); err != nil {
		t.Fatal(err)
	}
	if err := VerifyFile(path, "00"+sum[2:]); err == nil {
		t.Fatal("expected mismatch")
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := wd
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

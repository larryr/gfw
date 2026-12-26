//go:build vm || qemu

package vm

import (
	"os"
	"path/filepath"
	"testing"
)

func e2eRoot(t *testing.T) string {
	t.Helper()
	return repoRoot(t)
}

func skipIfNoNet(t *testing.T) {
	t.Helper()
	if reason := SkipNetReason(); reason != "" {
		t.Skip(reason)
	}
}

func skipIfNoQEMU(t *testing.T) {
	t.Helper()
	if reason := SkipQEMUReason(); reason != "" {
		t.Skip(reason)
	}
}

func workDir(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join(ArtifactDir(e2eRoot(t)), name, "work")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func reportSuite(t *testing.T, results []SuiteResult) {
	t.Helper()
	failed := false
	for _, r := range results {
		if r.OK {
			t.Logf("%s PASS %s", r.ID, r.Detail)
			continue
		}
		failed = true
		t.Errorf("%s FAIL %s", r.ID, r.Detail)
	}
	if failed {
		t.FailNow()
	}
}

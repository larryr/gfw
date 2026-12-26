package vm

import (
	"fmt"
	"os"
	"path/filepath"
)

// CaseDir is artifacts/<target>/<case>/.
func CaseDir(root, target, caseID string) string {
	return filepath.Join(ArtifactDir(root), target, caseID)
}

// SaveFailure writes diagnostic blobs for R-VM-08.
func SaveFailure(dir string, files map[string][]byte) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), body, 0644); err != nil {
			return err
		}
	}
	return nil
}

// CopyIfExists copies src to dst when src is present.
func CopyIfExists(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0644)
}

// KeepArtifacts reports --keep via GFW_VM_KEEP=1.
func KeepArtifacts() bool {
	return os.Getenv("GFW_VM_KEEP") == "1"
}

func artifactNote(target, caseID string) string {
	return fmt.Sprintf("artifacts/%s/%s", target, caseID)
}

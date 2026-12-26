package vm

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Image is one pinned guest disk (R-VM-06).
type Image struct {
	Name      string
	Version   string
	SHA256    string
	URL       string
	Filename  string
	InnerSHA  string
	InnerFile string
}

// LoadLock parses testdata/vm/images.lock.
func LoadLock(path string) ([]Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Image
	sc := bufio.NewScanner(f)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 5 && len(fields) != 7 {
			return nil, fmt.Errorf("%s:%d: want 5 or 7 fields, got %d", path, lineNo, len(fields))
		}
		img := Image{
			Name:     fields[0],
			Version:  fields[1],
			SHA256:   strings.ToLower(fields[2]),
			URL:      fields[3],
			Filename: fields[4],
		}
		if len(img.SHA256) != 64 {
			return nil, fmt.Errorf("%s:%d: sha256 must be 64 hex chars", path, lineNo)
		}
		if len(fields) == 7 {
			img.InnerSHA = strings.ToLower(fields[5])
			img.InnerFile = fields[6]
		}
		out = append(out, img)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s: no images", path)
	}
	return out, nil
}

// FindImage returns the named lock entry.
func FindImage(images []Image, name string) (Image, error) {
	for _, img := range images {
		if img.Name == name {
			return img, nil
		}
	}
	return Image{}, fmt.Errorf("images.lock: missing %q", name)
}

// FileSHA256 hashes a file.
func FileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// VerifyFile checks path against want hex digest.
func VerifyFile(path, want string) error {
	got, err := FileSHA256(path)
	if err != nil {
		return err
	}
	if !strings.EqualFold(got, want) {
		return fmt.Errorf("%s: sha256 %s != pinned %s", path, got, want)
	}
	return nil
}

// CacheDir is GFW_VM_CACHE or <root>/.cache/vm.
func CacheDir(root string) string {
	if d := os.Getenv("GFW_VM_CACHE"); d != "" {
		return d
	}
	return filepath.Join(root, ".cache", "vm")
}

// ArtifactDir is GFW_VM_ARTIFACTS or <root>/artifacts.
func ArtifactDir(root string) string {
	if d := os.Getenv("GFW_VM_ARTIFACTS"); d != "" {
		return d
	}
	return filepath.Join(root, "artifacts")
}

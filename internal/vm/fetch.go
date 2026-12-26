package vm

import (
	"archive/zip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// EnsureImage downloads and checksums a pinned image into cache.
func EnsureImage(root string, img Image) (string, error) {
	cache := CacheDir(root)
	if err := os.MkdirAll(cache, 0755); err != nil {
		return "", err
	}
	dst := filepath.Join(cache, img.Filename)
	if err := VerifyFile(dst, img.SHA256); err != nil {
		if err := download(img.URL, dst); err != nil {
			return "", err
		}
		if err := VerifyFile(dst, img.SHA256); err != nil {
			_ = os.Remove(dst)
			return "", err
		}
	}
	if img.InnerFile == "" {
		return dst, nil
	}
	inner := filepath.Join(cache, img.InnerFile)
	if err := VerifyFile(inner, img.InnerSHA); err != nil {
		if err := unzipOne(dst, img.InnerFile, inner); err != nil {
			return "", err
		}
		if err := VerifyFile(inner, img.InnerSHA); err != nil {
			_ = os.Remove(inner)
			return "", err
		}
	}
	return inner, nil
}

func download(url, dst string) error {
	tmp := dst + ".part"
	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("fetch %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("fetch %s: HTTP %d", url, resp.StatusCode)
	}
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(f, resp.Body)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return closeErr
	}
	return os.Rename(tmp, dst)
}

func unzipOne(zipPath, name, dst string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, f := range r.File {
		if filepath.Base(f.Name) != name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		tmp := dst + ".part"
		out, err := os.Create(tmp)
		if err != nil {
			rc.Close()
			return err
		}
		_, copyErr := io.Copy(out, rc)
		_ = rc.Close()
		_ = out.Close()
		if copyErr != nil {
			_ = os.Remove(tmp)
			return copyErr
		}
		return os.Rename(tmp, dst)
	}
	return fmt.Errorf("%s: %s not in zip", zipPath, name)
}

// EnsureNamed loads images.lock and fetches name (linux|chr).
func EnsureNamed(root, name string) (Image, string, error) {
	imgs, err := LoadLock(filepath.Join(root, "testdata/vm/images.lock"))
	if err != nil {
		return Image{}, "", err
	}
	img, err := FindImage(imgs, name)
	if err != nil {
		return Image{}, "", err
	}
	path, err := EnsureImage(root, img)
	return img, path, err
}

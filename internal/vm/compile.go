package vm

import (
	"fmt"
	"os"
	"path/filepath"

	"larryr/gfw/internal/backend"
	"larryr/gfw/internal/backend/linux"
	"larryr/gfw/internal/backend/mikrotik"
	"larryr/gfw/internal/check"
	"larryr/gfw/internal/diag"
	"larryr/gfw/internal/sema"
	"larryr/gfw/internal/syntax"
)

// CompileResult is a checked policy lowered to one target.
type CompileResult struct {
	Diags     diag.List
	Artifacts []backend.Artifact
}

// CompilePolicy parses, checks, and lowers path for linux or mikrotik.
func CompilePolicy(path, target string) (CompileResult, error) {
	file, diags := syntax.ParseFile(path)
	out := CompileResult{Diags: diags}
	if diags.HasErrors() {
		return out, fmt.Errorf("parse %s: %s", path, diag.FormatText(diags.Errors(), false))
	}
	sem := sema.Analyze(file)
	out.Diags = append(out.Diags, sem.Diags...)
	if sem.Diags.HasErrors() {
		return out, fmt.Errorf("sema %s: %s", path, diag.FormatText(sem.Diags.Errors(), false))
	}
	chk := check.Run(sem.Policy)
	out.Diags = append(out.Diags, chk...)
	if chk.HasErrors() {
		return out, fmt.Errorf("check %s: %s", path, diag.FormatText(chk.Errors(), false))
	}
	var tgt backend.Target
	switch target {
	case "linux":
		tgt = linux.Target{}
	case "mikrotik", "routeros", "chr":
		tgt = mikrotik.Target{}
	default:
		return out, fmt.Errorf("unknown target %q", target)
	}
	arts, td := tgt.Lower(sem.Policy)
	out.Diags = append(out.Diags, td...)
	out.Artifacts = arts
	if td.HasErrors() {
		return out, fmt.Errorf("lower %s: %s", path, diag.FormatText(td.Errors(), false))
	}
	return out, nil
}

// WriteArtifacts writes compile output into dir.
func WriteArtifacts(dir string, arts []backend.Artifact) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	for _, a := range arts {
		mode := os.FileMode(0644)
		if filepath.Ext(a.Name) == ".sh" {
			mode = 0755
		}
		if err := os.WriteFile(filepath.Join(dir, a.Name), a.Content, mode); err != nil {
			return err
		}
	}
	return nil
}

// CheckLockout compiles path and reports whether E-SEM-LOCKOUT fired.
func CheckLockout(path string) (bool, diag.List, error) {
	file, diags := syntax.ParseFile(path)
	if diags.HasErrors() {
		return false, diags, fmt.Errorf("parse: %s", diag.FormatText(diags.Errors(), false))
	}
	sem := sema.Analyze(file)
	all := append(diag.List{}, diags...)
	all = append(all, sem.Diags...)
	if sem.Diags.HasErrors() {
		return false, all, fmt.Errorf("sema: %s", diag.FormatText(sem.Diags.Errors(), false))
	}
	chk := check.Run(sem.Policy)
	all = append(all, chk...)
	for _, d := range chk {
		if d.Code == diag.ESemLockout {
			return true, all, nil
		}
	}
	return false, all, nil
}

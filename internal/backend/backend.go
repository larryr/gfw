// Package backend is the target lowering interface and shared IR helpers.
// Concrete emitters live in backend/linux and backend/mikrotik.
// Lookup lives in cmd/gfw so this package does not import the emitters
// (that would cycle: emitters import these helpers).
package backend

import (
	"larryr/gfw/internal/diag"
	"larryr/gfw/internal/ir"
)

// Artifact is one output file.
type Artifact struct {
	Name    string
	Content []byte
}

// Target lowers IR to target artifacts.
type Target interface {
	Name() string
	Lower(p *ir.Policy) ([]Artifact, diag.List)
}

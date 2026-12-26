// Package backend is the target lowering interface. Branch 3 implements
// Linux and RouterOS emitters; Branch 2 ships the hook only.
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

// Stub is a Branch 2 placeholder that refuses lowering.
type Stub struct {
	TargetName string
}

func (s Stub) Name() string { return s.TargetName }

func (s Stub) Lower(p *ir.Policy) ([]Artifact, diag.List) {
	return nil, diag.List{diag.Errorf(diag.ETgtBackend, diag.Span{Line: 1, Col: 1},
		"target %s lowering lands in Branch 3; use --emit=ir", s.TargetName)}
}

// Lookup returns a target by CLI name.
func Lookup(name string) Target {
	switch name {
	case "linux", "routeros", "mikrotik":
		if name == "mikrotik" {
			name = "routeros"
		}
		return Stub{TargetName: name}
	}
	return nil
}

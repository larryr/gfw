package syntax

import "larryr/gfw/internal/diag"

// Pos is a 1-based source position.
type Pos struct {
	File   string
	Offset int
	Line   int
	Col    int
}

func (p Pos) Span() diag.Span {
	return diag.Span{File: p.File, Line: p.Line, Col: p.Col}
}

func (p Pos) String() string { return p.Span().String() }

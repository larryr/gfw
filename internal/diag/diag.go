// Package diag holds structured compiler diagnostics shared by every
// pipeline stage. Humans and agents consume the same codes and spans.
package diag

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Severity classifies a diagnostic.
type Severity int

const (
	Error Severity = iota
	Warning
)

func (s Severity) String() string {
	if s == Warning {
		return "warning"
	}
	return "error"
}

// Span is a source location. Line and Col are 1-based.
type Span struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Col  int    `json:"col"`
}

func (s Span) String() string {
	if s.File == "" {
		return fmt.Sprintf("%d:%d", s.Line, s.Col)
	}
	return fmt.Sprintf("%s:%d:%d", s.File, s.Line, s.Col)
}

// Diagnostic is one user-facing finding.
type Diagnostic struct {
	Code     string   `json:"code"`
	Severity Severity `json:"-"`
	Message  string   `json:"message"`
	File     string   `json:"file"`
	Line     int      `json:"line"`
	Col      int      `json:"col"`
	Hint     string   `json:"hint,omitempty"`
}

func (d Diagnostic) Span() Span {
	return Span{File: d.File, Line: d.Line, Col: d.Col}
}

// Errorf builds an error diagnostic.
func Errorf(code string, sp Span, format string, args ...any) Diagnostic {
	return Diagnostic{
		Code:     code,
		Severity: Error,
		Message:  fmt.Sprintf(format, args...),
		File:     sp.File,
		Line:     sp.Line,
		Col:      sp.Col,
	}
}

// Warnf builds a warning diagnostic.
func Warnf(code string, sp Span, format string, args ...any) Diagnostic {
	d := Errorf(code, sp, format, args...)
	d.Severity = Warning
	return d
}

// WithHint attaches a migration or repair hint.
func (d Diagnostic) WithHint(hint string) Diagnostic {
	d.Hint = hint
	return d
}

// List is an ordered collection of diagnostics.
type List []Diagnostic

func (l List) HasErrors() bool {
	for _, d := range l {
		if d.Severity == Error {
			return true
		}
	}
	return false
}

func (l List) Errors() List {
	var out List
	for _, d := range l {
		if d.Severity == Error {
			out = append(out, d)
		}
	}
	return out
}

func (l List) Warnings() List {
	var out List
	for _, d := range l {
		if d.Severity == Warning {
			out = append(out, d)
		}
	}
	return out
}

// PromoteWarnings turns warnings into errors (--strict).
func (l List) PromoteWarnings() List {
	out := make(List, len(l))
	for i, d := range l {
		if d.Severity == Warning {
			d.Severity = Error
		}
		out[i] = d
	}
	return out
}

// SortStable orders by file, line, col, code.
func (l List) SortStable() {
	sort.SliceStable(l, func(i, j int) bool {
		a, b := l[i], l[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Col != b.Col {
			return a.Col < b.Col
		}
		return a.Code < b.Code
	})
}

// FormatText renders diagnostics for stderr. Codes always appear.
func FormatText(list List, color bool) string {
	var b strings.Builder
	for _, d := range list {
		sev := d.Severity.String()
		if color {
			if d.Severity == Error {
				sev = "\x1b[31m" + sev + "\x1b[0m"
			} else {
				sev = "\x1b[33m" + sev + "\x1b[0m"
			}
		}
		fmt.Fprintf(&b, "%s: %s: %s: %s\n", d.Span(), sev, d.Code, d.Message)
		if d.Hint != "" {
			fmt.Fprintf(&b, "  hint: %s\n", d.Hint)
		}
	}
	return b.String()
}

// JSONItem is the wire form used in check/compile JSON.
type JSONItem struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	File    string `json:"file"`
	Line    int    `json:"line"`
	Col     int    `json:"col"`
	Hint    string `json:"hint,omitempty"`
}

func toJSONItems(list List) []JSONItem {
	out := make([]JSONItem, 0, len(list))
	for _, d := range list {
		out = append(out, JSONItem{
			Code: d.Code, Message: d.Message,
			File: d.File, Line: d.Line, Col: d.Col, Hint: d.Hint,
		})
	}
	return out
}

// MarshalList encodes diagnostics as JSON items.
func MarshalList(list List) []JSONItem { return toJSONItems(list) }

// MustJSON is a tiny helper for tests.
func MustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

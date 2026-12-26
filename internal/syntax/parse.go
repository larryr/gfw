package syntax

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"larryr/gfw/internal/diag"
)

// ParseFile loads path, expands @include, and returns the merged AST.
func ParseFile(path string) (*File, diag.List) {
	return parseFile(path, map[string]bool{}, map[string]bool{})
}

// ParseSource parses a single buffer. Includes are resolved relative to dir.
func ParseSource(file, src, dir string) (*File, diag.List) {
	p := newParser(file, src)
	f := p.parseFile()
	if dir == "" {
		dir = "."
	}
	diags := append(diag.List{}, p.diags...)
	merged, more := expandIncludes(f, dir, map[string]bool{absOr(file): true}, map[string]bool{})
	diags = append(diags, more...)
	return merged, diags
}

func absOr(path string) string {
	a, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return a
}

func parseFile(path string, visiting, done map[string]bool) (*File, diag.List) {
	abs := absOr(path)
	if visiting[abs] {
		return nil, diag.List{diag.Errorf(diag.ESynInclude, diag.Span{File: path, Line: 1, Col: 1},
			"include cycle involving %s", path)}
	}
	if done[abs] {
		return &File{Path: path}, nil
	}
	visiting[abs] = true
	defer delete(visiting, abs)

	b, err := os.ReadFile(path)
	if err != nil {
		return nil, diag.List{diag.Errorf(diag.ESynInclude, diag.Span{File: path, Line: 1, Col: 1},
			"cannot read %s: %v", path, err)}
	}
	p := newParser(path, string(b))
	f := p.parseFile()
	diags := append(diag.List{}, p.diags...)
	merged, more := expandIncludes(f, filepath.Dir(path), visiting, done)
	diags = append(diags, more...)
	done[abs] = true
	return merged, diags
}

func expandIncludes(f *File, dir string, visiting, done map[string]bool) (*File, diag.List) {
	if f == nil {
		return nil, nil
	}
	var diags diag.List
	out := &File{Path: f.Path}
	mergeInto(out, f)
	for _, inc := range f.Includes {
		if filepath.IsAbs(inc.Path) {
			diags = append(diags, diag.Errorf(diag.ESynInclude, inc.Pos.Span(),
				"absolute include path %q rejected", inc.Path))
			continue
		}
		childPath := filepath.Join(dir, inc.Path)
		child, more := parseFile(childPath, visiting, done)
		diags = append(diags, more...)
		if child != nil {
			if err := mergeInto(out, child); err != nil {
				diags = append(diags, diag.Errorf(diag.ESynDup, inc.Pos.Span(), "%s", err.Error()))
			}
		}
	}
	out.Includes = f.Includes
	return out, diags
}

func mergeInto(dst, src *File) error {
	if src.Options != nil {
		if dst.Options != nil && dst != src {
			return fmt.Errorf("duplicate options section")
		}
		if dst.Options == nil {
			dst.Options = src.Options
		}
	}
	if src.Ifaces != nil {
		if dst.Ifaces != nil && dst.Ifaces != src.Ifaces {
			return fmt.Errorf("duplicate interfaces section")
		}
		if dst.Ifaces == nil {
			dst.Ifaces = src.Ifaces
		}
	}
	if src.Aliases != nil {
		if dst.Aliases != nil && dst.Aliases != src.Aliases {
			return fmt.Errorf("duplicate aliases section")
		}
		if dst.Aliases == nil {
			dst.Aliases = src.Aliases
		}
	}
	if src.Firewall != nil {
		if dst.Firewall != nil && dst.Firewall != src.Firewall {
			return fmt.Errorf("duplicate firewall section")
		}
		if dst.Firewall == nil {
			dst.Firewall = src.Firewall
		}
	}
	if src.Routes != nil {
		if dst.Routes != nil && dst.Routes != src.Routes {
			return fmt.Errorf("duplicate routes section")
		}
		if dst.Routes == nil {
			dst.Routes = src.Routes
		}
	}
	if src.QoS != nil {
		if dst.QoS != nil && dst.QoS != src.QoS {
			return fmt.Errorf("duplicate qos section")
		}
		if dst.QoS == nil {
			dst.QoS = src.QoS
		}
	}
	if src.Defaults != nil {
		if dst.Defaults != nil && dst.Defaults != src.Defaults {
			return fmt.Errorf("duplicate defaults section")
		}
		if dst.Defaults == nil {
			dst.Defaults = src.Defaults
		}
	}
	dst.Native = append(dst.Native, src.Native...)
	return nil
}

type parser struct {
	file  string
	src   string
	lex   *Lexer
	tok   Token
	diags diag.List
}

func newParser(file, src string) *parser {
	p := &parser{file: file, src: src, lex: NewLexer(file, src)}
	p.next()
	return p
}

func (p *parser) next() {
	for {
		p.tok = p.lex.Next()
		if p.tok.Kind == Comment {
			continue
		}
		break
	}
	p.diags = append(p.diags, p.lex.Diags...)
	p.lex.Diags = nil
}

func (p *parser) skipNL() {
	for p.tok.Kind == Newline {
		p.next()
	}
}

func (p *parser) err(code, format string, args ...any) {
	p.diags = append(p.diags, diag.Errorf(code, p.tok.Pos.Span(), format, args...))
}

func (p *parser) errAt(pos Pos, code, format string, args ...any) {
	p.diags = append(p.diags, diag.Errorf(code, pos.Span(), format, args...))
}

func (p *parser) parseFile() *File {
	f := &File{Path: p.file}
	p.skipNL()
	if p.tok.Kind == EOF {
		p.err(diag.ESynEmpty, "empty policy")
		return f
	}
	seen := map[Kind]bool{}
	for p.tok.Kind != EOF {
		p.skipNL()
		if p.tok.Kind == EOF {
			break
		}
		if p.tok.Kind == At {
			inc := p.parseInclude()
			f.Includes = append(f.Includes, inc)
			continue
		}
		switch p.tok.Kind {
		case KwOptions:
			if seen[KwOptions] {
				p.err(diag.ESynDup, "duplicate options section")
			}
			seen[KwOptions] = true
			f.Options = p.parseOptions()
		case KwInterfaces:
			if seen[KwInterfaces] {
				p.err(diag.ESynDup, "duplicate interfaces section")
			}
			seen[KwInterfaces] = true
			f.Ifaces = p.parseIfaces()
		case KwAliases:
			if seen[KwAliases] {
				p.err(diag.ESynDup, "duplicate aliases section")
			}
			seen[KwAliases] = true
			f.Aliases = p.parseAliases()
		case KwFirewall:
			if seen[KwFirewall] {
				p.err(diag.ESynDup, "duplicate firewall section")
			}
			seen[KwFirewall] = true
			f.Firewall = p.parseFirewall()
		case KwRoutes:
			if seen[KwRoutes] {
				p.err(diag.ESynDup, "duplicate routes section")
			}
			seen[KwRoutes] = true
			f.Routes = p.parseRoutes()
		case KwQoS:
			if seen[KwQoS] {
				p.err(diag.ESynDup, "duplicate qos section")
			}
			seen[KwQoS] = true
			f.QoS = p.parseQoS()
		case KwDefaults:
			if seen[KwDefaults] {
				p.err(diag.ESynDup, "duplicate defaults section")
			}
			seen[KwDefaults] = true
			f.Defaults = p.parseDefaults()
		case KwNative:
			f.Native = append(f.Native, p.parseNative())
		default:
			// 2020 uppercase headers
			if p.tok.Kind == Ident && p.tok.Lit == strings.ToUpper(p.tok.Lit) && len(p.tok.Lit) > 2 {
				p.diags = append(p.diags, diag.Errorf(diag.ESyn2020, p.tok.Pos.Span(),
					"2020 section header %q is not v2", p.tok.Lit).
					WithHint("use lowercase sections such as options { }"))
			} else {
				p.err(diag.ESynSection, "expected section or @include, got %s", p.tok)
			}
			p.syncLine()
			if p.tok.Kind != EOF && p.tok.Kind != Newline {
				p.next()
			}
		}
	}
	return f
}

func (p *parser) syncLine() {
	start := p.tok.Pos.Offset
	for p.tok.Kind != Newline && p.tok.Kind != EOF && p.tok.Kind != RBrace {
		p.next()
		if p.tok.Pos.Offset == start && p.tok.Kind != EOF {
			p.next()
			break
		}
		start = p.tok.Pos.Offset
	}
}

func (p *parser) parseInclude() Include {
	pos := p.tok.Pos
	p.next()
	if p.tok.Kind != KwInclude && !(p.tok.Kind == Ident && p.tok.Lit == "include") {
		p.err(diag.ESynInclude, "expected @include")
		p.syncLine()
		return Include{Pos: pos}
	}
	p.next()
	if p.tok.Kind != String {
		p.diags = append(p.diags, diag.Errorf(diag.ESyn2020, p.tok.Pos.Span(),
			"@include requires a quoted path").
			WithHint(`write @include "file.gfw"`))
		p.syncLine()
		return Include{Pos: pos}
	}
	path := p.tok.Lit
	p.next()
	return Include{Path: path, Pos: pos}
}

func (p *parser) expect(k Kind) bool {
	if p.tok.Kind != k {
		p.err(diag.ESynUnexpected, "expected %s, got %s", k, p.tok)
		return false
	}
	p.next()
	return true
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

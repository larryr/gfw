package syntax

import "larryr/gfw/internal/diag"

func (p *parser) parseNative() NativeSec {
	sec := NativeSec{Pos: p.tok.Pos}
	p.next()
	if p.tok.Kind == KwLinux || p.tok.Kind == KwRouterOS {
		sec.Target = p.tok.Lit
		p.next()
	} else if p.tok.Kind == LBrace {
		p.diags = append(p.diags, diag.Errorf(diag.ESynNative, sec.Pos.Span(),
			"untagged native block is 2020 syntax").
			WithHint("use native linux { ... } or native routeros { ... }"))
	} else {
		p.err(diag.ESynNative, "expected linux or routeros after native")
	}
	p.skipNL()
	if !p.expect(LBrace) {
		return sec
	}
	start := p.lex.off
	depth := 1
	i := start
	lineStart := start
	for i < len(p.src) && depth > 0 {
		if p.src[i] == '{' {
			depth++
		} else if p.src[i] == '}' {
			depth--
			if depth == 0 {
				line := trimRaw(p.src[lineStart:i])
				if line != "" {
					sec.Lines = append(sec.Lines, line)
				}
				break
			}
		} else if p.src[i] == '\n' {
			line := trimRaw(p.src[lineStart:i])
			if line != "" && depth > 0 {
				sec.Lines = append(sec.Lines, line)
			}
			lineStart = i + 1
		}
		i++
	}
	for p.lex.off < i+1 && p.lex.off < len(p.src) {
		p.lex.next()
	}
	p.next()
	for _, ln := range sec.Lines {
		if len(ln) >= 2 && ln[0] == '-' && ln[1] == 'A' {
			p.diags = append(p.diags, diag.Errorf(diag.ESyn2020, sec.Pos.Span(),
				"iptables native line %q is not v2", ln).
				WithHint("rewrite as firewall rules or native linux nftables text"))
		}
	}
	return sec
}

func trimRaw(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\r') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	if len(s) > 0 && s[0] == '#' {
		return ""
	}
	return s
}

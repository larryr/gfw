package syntax

import (
	"net/netip"
	"strings"

	"larryr/gfw/internal/diag"
)

func (p *parser) parseFirewall() *FirewallSec {
	sec := &FirewallSec{Pos: p.tok.Pos}
	p.next()
	p.skipNL()
	if !p.expect(LBrace) {
		return sec
	}
	p.skipNL()
	for p.tok.Kind != RBrace && p.tok.Kind != EOF {
		if p.tok.Kind == LBrace {
			item := FWItem{Seq: true, Pos: p.tok.Pos}
			p.next()
			p.skipNL()
			for p.tok.Kind != RBrace && p.tok.Kind != EOF {
				if p.tok.Kind == LBrace {
					p.errAt(p.tok.Pos, diag.ESynNest, "nested sequences are not allowed")
					p.syncLine()
					p.skipNL()
					continue
				}
				st := p.parseFWStmt()
				item.Body = append(item.Body, st)
				p.skipNL()
			}
			p.expect(RBrace)
			sec.Items = append(sec.Items, item)
			p.skipNL()
			continue
		}
		st := p.parseFWStmt()
		sec.Items = append(sec.Items, FWItem{Stmt: &st, Pos: st.Pos})
		p.skipNL()
	}
	p.expect(RBrace)
	return sec
}

func (p *parser) parseFWStmt() FWStmt {
	st := FWStmt{Pos: p.tok.Pos}
	st.Src = p.parseEndpoint()
	if p.tok.Kind == LBrack {
		st.SNAT = p.parseNAT(true)
	}
	switch p.tok.Kind {
	case Allow:
		st.Op = ">"
		p.next()
	case TwoWay:
		st.Op = "<>"
		p.next()
	case Drop:
		st.Op = "/"
		p.next()
	case Reject:
		st.Op = "//"
		p.next()
	default:
		p.err(diag.ESynUnexpected, "expected firewall operator, got %s", p.tok)
		p.syncLine()
		return st
	}
	if p.tok.Kind == LBrack && p.bracketIsDNAT() {
		st.DNAT = p.parseNAT(false)
	}
	st.Dst = p.parseEndpoint()
	// destination ports may also appear as dst:ports already handled in endpoint.
	// statement-level ports: "mypc : 8080" after dest without port
	if st.Dst.Ports.Any && (p.tok.Kind == Colon) {
		p.next()
		st.Dst.Ports = p.parsePorts()
	}
	if st.Dst.Ports.Any && p.tok.Kind == Colon {
		p.next()
		st.Ports = p.parsePorts()
	}
	if !st.Dst.Ports.Any {
		st.Ports = st.Dst.Ports
	} else if !st.Src.Ports.Any && st.Ports.Any {
		st.Ports = st.Src.Ports
	}
	st.Proto = p.parseProtoList()
	return st
}

func (p *parser) parseNAT(snat bool) *NATLit {
	n := &NATLit{Pos: p.tok.Pos}
	p.next() // [
	if snat && p.tok.Kind == Dot {
		n.Masq = true
		p.next()
		p.expect(RBrack)
		return n
	}
	n.Host = p.parseAddrOrName()
	if p.tok.Kind == Colon {
		p.next()
		if p.tok.Kind == Int {
			n.Port = atoi(p.tok.Lit)
			p.next()
		}
	} else if p.tok.Kind == KwPort {
		p.next()
		if p.tok.Kind == Int {
			n.Port = atoi(p.tok.Lit)
			p.next()
		}
	}
	p.expect(RBrack)
	return n
}

func (p *parser) parseEndpoint() Endpoint {
	ep := Endpoint{Pos: p.tok.Pos, Ports: PortLit{Any: true}}
	switch p.tok.Kind {
	case Star:
		ep.Any = true
		p.next()
	case KwLocal:
		ep.Local = true
		p.next()
		p.attachPorts(&ep)
	case Ident:
		ep.Name = p.tok.Lit
		p.next()
		p.attachPorts(&ep)
	case LBrack:
		// [IPv6]:port
		p.next()
		if p.tok.Kind != IPv6 {
			p.err(diag.ESynV6Port, "expected IPv6 address inside brackets")
			p.syncLine()
			return ep
		}
		ep.Addr = AddrLit{Text: p.tok.Lit, Prefix: -1, Family: 6, Pos: p.tok.Pos}
		p.next()
		if !p.expect(RBrack) {
			return ep
		}
		if p.tok.Kind == Colon {
			p.next()
			ep.Ports = p.parsePorts()
		} else {
			p.err(diag.ESynV6Port, "bracketed IPv6 endpoint requires :port")
		}
	case IPv4:
		ep.Addr = p.parseAddrMaybePrefix()
		p.attachPorts(&ep)
	case IPv6:
		lit := p.tok.Lit
		pos := p.tok.Pos
		ep.Addr = p.parseAddrMaybePrefix()
		if p.tok.Kind == Colon {
			p.diags = append(p.diags, diag.Errorf(diag.ESynV6Port, pos.Span(),
				"IPv6 address with port requires brackets").
				WithHint("write [2001:db8::1]:443"))
			p.next()
			ep.Ports = p.parsePorts()
		} else if looksLikeV6PlusPort(lit) {
			// Valid IPv6 is accepted as a host. A trailing :port that makes
			// the literal an invalid address is the 2020 port form.
			if _, err := parseV6(lit); err != nil {
				p.diags = append(p.diags, diag.Errorf(diag.ESynV6Port, pos.Span(),
					"ambiguous IPv6/port form %q; ports require brackets", lit).
					WithHint("write [2001:db8::1]:80"))
			}
		}
	case LParen:
		ep.Name = p.parseParenListName()
	default:
		if p.tok.Kind.IsKeyword() {
			ep.Name = p.tok.Lit
			p.next()
			p.attachPorts(&ep)
			break
		}
		p.err(diag.ESynUnexpected, "expected endpoint, got %s", p.tok)
		p.syncLine()
	}
	return ep
}

// bracketIsDNAT distinguishes DNAT `[wan:443]` from an IPv6 endpoint `[2001:db8::1]:443`.
func (p *parser) bracketIsDNAT() bool {
	// Current token is '['. Look at the raw source after it.
	i := p.tok.Pos.Offset + 1
	for i < len(p.src) && (p.src[i] == ' ' || p.src[i] == '\t') {
		i++
	}
	if i >= len(p.src) {
		return true
	}
	// IPv6 literals contain ':' before ']'. DNAT hosts are names or IPv4.
	j := i
	for j < len(p.src) && p.src[j] != ']' && p.src[j] != '\n' {
		j++
	}
	inner := p.src[i:j]
	colons := 0
	for k := 0; k < len(inner); k++ {
		if inner[k] == ':' {
			colons++
		}
	}
	return colons < 2
}

func (p *parser) parseParenListName() string {
	// Encode list endpoints as "(a,b,c)" so sema can expand.
	p.next()
	var parts []string
	for p.tok.Kind != RParen && p.tok.Kind != EOF {
		parts = append(parts, p.tok.Lit)
		p.next()
		if p.tok.Kind == Comma {
			p.next()
		}
	}
	p.expect(RParen)
	return "(" + strings.Join(parts, ",") + ")"
}

func (p *parser) attachPorts(ep *Endpoint) {
	if p.tok.Kind == Colon {
		p.next()
		ep.Ports = p.parsePorts()
	}
}

func (p *parser) parsePorts() PortLit {
	pl := PortLit{Pos: p.tok.Pos}
	if p.tok.Kind == LParen {
		p.next()
		for p.tok.Kind != RParen && p.tok.Kind != EOF {
			pl.Items = append(pl.Items, p.parsePortItem())
			if p.tok.Kind == Comma {
				p.next()
				continue
			}
			break
		}
		p.expect(RParen)
		return pl
	}
	pl.Items = append(pl.Items, p.parsePortItem())
	return pl
}

func (p *parser) parsePortItem() PortItem {
	it := PortItem{Pos: p.tok.Pos}
	if p.tok.Kind != Int {
		p.err(diag.ESynUnexpected, "expected port number")
		return it
	}
	it.Lo = atoi(p.tok.Lit)
	it.Hi = it.Lo
	p.next()
	if p.tok.Kind == Hyphen {
		p.next()
		if p.tok.Kind != Int {
			p.err(diag.ESynUnexpected, "expected port range end")
			return it
		}
		it.Hi = atoi(p.tok.Lit)
		p.next()
	}
	return it
}

func (p *parser) parseProtoList() []string {
	if p.tok.Kind == LParen {
		p.next()
		var out []string
		for p.tok.Kind != RParen && p.tok.Kind != EOF {
			if n := protoName(p.tok.Kind); n != "" {
				out = append(out, n)
				p.next()
			} else {
				p.err(diag.ESynUnexpected, "expected protocol")
				p.next()
			}
			if p.tok.Kind == Comma {
				p.next()
			}
		}
		p.expect(RParen)
		return out
	}
	if n := protoName(p.tok.Kind); n != "" {
		p.next()
		return []string{n}
	}
	return nil
}

func looksLikeV6PlusPort(lit string) bool {
	return strings.Count(lit, ":") >= 2
}

func parseV6(lit string) (netip.Addr, error) {
	return netip.ParseAddr(lit)
}

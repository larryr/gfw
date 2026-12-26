package syntax

import (
	"larryr/gfw/internal/diag"
)

func (p *parser) parseOptions() *OptionsSec {
	sec := &OptionsSec{Pos: p.tok.Pos}
	p.next()
	p.skipNL()
	if !p.expect(LBrace) {
		return sec
	}
	p.skipNL()
	for p.tok.Kind != RBrace && p.tok.Kind != EOF {
		st := OptionStmt{Pos: p.tok.Pos}
		if p.tok.Kind == KwMgmt {
			p.next()
			st.Key = "mgmt"
			st.Mgmt = p.parseMgmt()
			sec.Stmts = append(sec.Stmts, st)
			p.skipNL()
			continue
		}
		if p.tok.Kind != Ident && !p.tok.Kind.IsKeyword() {
			p.err(diag.ESynUnexpected, "expected option name")
			p.syncLine()
			p.skipNL()
			continue
		}
		st.Key = p.tok.Lit
		p.next()
		if p.tok.Kind == Newline || p.tok.Kind == RBrace {
			p.err(diag.ESynOption, "option %s needs a value", st.Key)
		} else {
			st.Value = p.tok.Lit
			p.next()
		}
		sec.Stmts = append(sec.Stmts, st)
		p.skipNL()
	}
	p.expect(RBrace)
	return sec
}

func (p *parser) parseMgmt() *MgmtSpec {
	m := &MgmtSpec{Pos: p.tok.Pos}
	m.Src = p.parseEndpoint()
	if p.tok.Kind != Arrow {
		p.err(diag.ESynUnexpected, "expected -> in mgmt spec")
	} else {
		p.next()
	}
	m.Dst = p.parseEndpoint()
	if p.tok.Kind == KwTCP || p.tok.Kind == KwUDP || p.tok.Kind == KwICMP || p.tok.Kind == KwICMPv6 {
		m.Proto = protoName(p.tok.Kind)
		p.next()
	}
	return m
}

func protoName(k Kind) string {
	switch k {
	case KwTCP:
		return "tcp"
	case KwUDP:
		return "udp"
	case KwICMP:
		return "icmp"
	case KwICMPv6:
		return "icmpv6"
	}
	return ""
}

func (p *parser) parseIfaces() *IfaceSec {
	sec := &IfaceSec{Pos: p.tok.Pos}
	p.next()
	p.skipNL()
	if !p.expect(LBrace) {
		return sec
	}
	p.skipNL()
	for p.tok.Kind != RBrace && p.tok.Kind != EOF {
		st := IfaceStmt{Pos: p.tok.Pos}
		if p.tok.Kind != Ident && !p.tok.Kind.IsKeyword() {
			p.err(diag.ESynIdent, "expected interface name")
			p.syncLine()
			p.skipNL()
			continue
		}
		st.Name = p.tok.Lit
		p.next()
		if p.tok.Kind != Ident && !p.tok.Kind.IsKeyword() {
			p.err(diag.ESynUnexpected, "expected device name")
			p.syncLine()
			p.skipNL()
			continue
		}
		st.Device = p.tok.Lit
		p.next()
		if p.tok.Kind == KwVLAN {
			p.next()
			if p.tok.Kind != Int {
				p.err(diag.ESynUnexpected, "expected VLAN id")
			} else {
				st.VLAN = atoi(p.tok.Lit)
				st.HasVLAN = true
				p.next()
			}
		}
		if p.tok.Kind == KwNone {
			st.None = true
			p.next()
		} else {
			for p.tok.Kind == IPv4 || p.tok.Kind == IPv6 {
				st.Addrs = append(st.Addrs, p.parseAddrMaybePrefix())
			}
		}
		if p.tok.Kind == KwIgnore {
			st.Ignore = true
			p.next()
		}
		sec.Items = append(sec.Items, st)
		p.skipNL()
	}
	p.expect(RBrace)
	return sec
}

func (p *parser) parseAddrMaybePrefix() AddrLit {
	a := AddrLit{Text: p.tok.Lit, Prefix: -1, Pos: p.tok.Pos}
	if p.tok.Kind == IPv4 {
		a.Family = 4
	} else {
		a.Family = 6
	}
	p.next()
	if p.tok.Kind == Drop { // / immediately or as next token
		p.next()
		if p.tok.Kind != Int {
			p.err(diag.ESynUnexpected, "expected prefix length")
			return a
		}
		a.Prefix = atoi(p.tok.Lit)
		p.next()
	}
	return a
}

func (p *parser) parseAliases() *AliasSec {
	sec := &AliasSec{Pos: p.tok.Pos}
	p.next()
	p.skipNL()
	if !p.expect(LBrace) {
		return sec
	}
	p.skipNL()
	for p.tok.Kind != RBrace && p.tok.Kind != EOF {
		st := AliasStmt{Pos: p.tok.Pos}
		if p.tok.Kind != Ident && !p.tok.Kind.IsKeyword() {
			p.err(diag.ESynIdent, "expected alias name")
			p.syncLine()
			p.skipNL()
			continue
		}
		st.Name = p.tok.Lit
		p.next()
		st.RHS = p.parseAliasRHS()
		sec.Items = append(sec.Items, st)
		p.skipNL()
	}
	p.expect(RBrace)
	return sec
}

func (p *parser) parseAliasRHS() AliasRHS {
	rhs := AliasRHS{Pos: p.tok.Pos}
	switch p.tok.Kind {
	case LParen:
		rhs.Kind = "list"
		p.next()
		for p.tok.Kind != RParen && p.tok.Kind != EOF {
			rhs.Elems = append(rhs.Elems, p.parseAliasElem())
			if p.tok.Kind == Comma {
				p.next()
				continue
			}
			break
		}
		p.expect(RParen)
	case Ident:
		rhs.Kind = "name"
		rhs.Name = p.tok.Lit
		p.next()
	case IPv4, IPv6:
		from := p.parseAddrMaybePrefix()
		if p.tok.Kind == Hyphen {
			p.next()
			rhs.Kind = "range"
			rhs.From = from
			if p.tok.Kind != IPv4 && p.tok.Kind != IPv6 {
				p.err(diag.ESynUnexpected, "expected range end address")
			} else {
				rhs.To = p.parseAddrMaybePrefix()
			}
		} else {
			rhs.Kind = "host"
			rhs.Addr = from
		}
	default:
		p.err(diag.ESynUnexpected, "expected alias value")
		p.syncLine()
	}
	return rhs
}

func (p *parser) parseAliasElem() AliasRHS {
	return p.parseAliasRHS()
}

func (p *parser) parseRoutes() *RouteSec {
	sec := &RouteSec{Pos: p.tok.Pos}
	p.next()
	p.skipNL()
	if !p.expect(LBrace) {
		return sec
	}
	p.skipNL()
	for p.tok.Kind != RBrace && p.tok.Kind != EOF {
		st := RouteStmt{Pos: p.tok.Pos}
		switch p.tok.Kind {
		case KwDefault:
			st.Default = true
			p.next()
		case KwDefault6:
			st.Default6 = true
			p.next()
		case IPv4, IPv6:
			st.Dst = p.parseAddrMaybePrefix()
		default:
			p.err(diag.ESynUnexpected, "expected route destination")
			p.syncLine()
			p.skipNL()
			continue
		}
		if p.tok.Kind != KwVia {
			p.err(diag.ESynUnexpected, "expected via")
		} else {
			p.next()
		}
		st.Via = p.parseAddrOrName()
		if p.tok.Kind == KwDev {
			p.next()
			st.Dev = p.tok.Lit
			p.next()
		}
		if p.tok.Kind == KwMetric {
			p.next()
			if p.tok.Kind == Int {
				st.Metric = atoi(p.tok.Lit)
				st.HasMetric = true
				p.next()
			}
		}
		sec.Items = append(sec.Items, st)
		p.skipNL()
	}
	p.expect(RBrace)
	return sec
}

func (p *parser) parseAddrOrName() AddrOrName {
	n := AddrOrName{Pos: p.tok.Pos}
	switch p.tok.Kind {
	case Ident, KwLocal:
		n.Name = p.tok.Lit
		p.next()
	case IPv4, IPv6:
		n.Addr = p.parseAddrMaybePrefix()
	default:
		p.err(diag.ESynUnexpected, "expected address or name")
	}
	return n
}

func (p *parser) parseQoS() *QoSSec {
	sec := &QoSSec{Pos: p.tok.Pos}
	p.next()
	p.skipNL()
	if !p.expect(LBrace) {
		return sec
	}
	p.skipNL()
	for p.tok.Kind != RBrace && p.tok.Kind != EOF {
		st := QoSStmt{Pos: p.tok.Pos, Name: p.tok.Lit}
		p.next()
		if p.tok.Kind == KwRate {
			p.next()
		}
		st.Rate = p.tok.Lit
		if p.tok.Kind != Newline && p.tok.Kind != RBrace && p.tok.Kind != EOF {
			p.next()
		}
		sec.Items = append(sec.Items, st)
		p.skipNL()
	}
	p.expect(RBrace)
	return sec
}

func (p *parser) parseDefaults() *DefaultsSec {
	sec := &DefaultsSec{Pos: p.tok.Pos}
	p.next()
	p.skipNL()
	if !p.expect(LBrace) {
		return sec
	}
	p.skipNL()
	for p.tok.Kind != RBrace && p.tok.Kind != EOF {
		st := DefaultStmt{Pos: p.tok.Pos, Action: "drop"}
		switch p.tok.Kind {
		case KwIPv4, KwIPv6:
			st.Family = p.tok.Lit
			p.next()
			if p.tok.Kind == KwDrop || p.tok.Kind == Drop {
				st.Action = "drop"
				p.next()
			} else if p.tok.Kind == KwReject || p.tok.Kind == Reject {
				st.Action = "reject"
				p.next()
			} else {
				p.err(diag.ESynUnexpected, "expected drop or reject")
			}
		case Star:
			p.next()
			if p.tok.Kind == Drop {
				st.Action = "drop"
				p.next()
			} else if p.tok.Kind == Reject {
				st.Action = "reject"
				p.next()
			} else {
				p.err(diag.ESynUnexpected, "expected / or // in defaults")
			}
			if p.tok.Kind == Star {
				p.next()
			}
			st.Proto = p.parseProtoList()
		default:
			p.err(diag.ESynUnexpected, "expected default statement")
			p.syncLine()
		}
		sec.Items = append(sec.Items, st)
		p.skipNL()
	}
	p.expect(RBrace)
	return sec
}

package sema

import (
	"net/netip"
	"strings"

	"larryr/gfw/internal/diag"
	"larryr/gfw/internal/ir"
	"larryr/gfw/internal/syntax"
)

func (a *analyzer) aliases() {
	a.aliasAST = map[string]syntax.AliasRHS{}
	if a.file.Aliases == nil {
		return
	}
	for _, st := range a.file.Aliases.Items {
		if _, ok := a.names[st.Name]; ok {
			a.err(diag.ESemDup, st.Pos, "duplicate name %q", st.Name)
		}
		a.names[st.Name] = "alias"
		a.aliasAST[st.Name] = st.RHS
	}
	for _, st := range a.file.Aliases.Items {
		set, cyclic := a.expandAlias(st.Name, map[string]bool{})
		if cyclic {
			a.err(diag.ESemCycle, st.Pos, "alias cycle involving %q", st.Name)
			continue
		}
		a.policy.Aliases[st.Name] = set
	}
}

func (a *analyzer) expandAlias(name string, stack map[string]bool) (ir.Set, bool) {
	if stack[name] {
		return ir.Set{}, true
	}
	rhs, ok := a.aliasAST[name]
	if !ok {
		return ir.Set{}, false
	}
	stack[name] = true
	defer delete(stack, name)
	return a.expandRHS(rhs, stack)
}

func (a *analyzer) expandRHS(rhs syntax.AliasRHS, stack map[string]bool) (ir.Set, bool) {
	switch rhs.Kind {
	case "name":
		if _, ok := a.aliasAST[rhs.Name]; ok {
			return a.expandAlias(rhs.Name, stack)
		}
		if kind := a.names[rhs.Name]; kind == "iface" {
			return a.ifaceSet(rhs.Name), false
		}
		a.err(diag.ESemName, rhs.Pos, "unknown name %q", rhs.Name)
		return ir.Set{}, false
	case "host":
		return a.addrSet(rhs.Addr), false
	case "range":
		return a.rangeSet(rhs.From, rhs.To), false
	case "list":
		var out ir.Set
		for _, el := range rhs.Elems {
			s, cyc := a.expandRHS(el, stack)
			if cyc {
				return ir.Set{}, true
			}
			out = union(out, s)
		}
		return out, false
	}
	return ir.Set{}, false
}

func (a *analyzer) addrSet(lit syntax.AddrLit) ir.Set {
	pref, diags := parsePrefix(lit, true)
	a.diags = append(a.diags, diags...)
	if !pref.IsValid() {
		return ir.Set{}
	}
	if lit.Prefix < 0 {
		return ir.Set{Hosts: []netip.Addr{pref.Addr()}}
	}
	return ir.Set{Prefixes: []netip.Prefix{pref}}
}

func (a *analyzer) rangeSet(from, to syntax.AddrLit) ir.Set {
	fa, err1 := netip.ParseAddr(from.Text)
	ta, err2 := netip.ParseAddr(to.Text)
	if err1 != nil || err2 != nil {
		a.err(diag.ESemAddr, from.Pos, "invalid range address")
		return ir.Set{}
	}
	if ir.FamilyOf(fa) != ir.FamilyOf(ta) {
		a.err(diag.ESemFamily, from.Pos, "range mixes IPv4 and IPv6")
		return ir.Set{}
	}
	if fa.Compare(ta) > 0 {
		a.err(diag.ESemRange, from.Pos, "range low > high")
		return ir.Set{}
	}
	return ir.Set{Ranges: []ir.AddrRange{{From: fa, To: ta}}}
}

func (a *analyzer) ifaceSet(name string) ir.Set {
	var s ir.Set
	for _, iface := range a.policy.Interfaces {
		if iface.Name != name {
			continue
		}
		s.Prefixes = append(s.Prefixes, iface.Prefixes...)
	}
	return s
}

func union(a, b ir.Set) ir.Set {
	a.Hosts = append(a.Hosts, b.Hosts...)
	a.Prefixes = append(a.Prefixes, b.Prefixes...)
	a.Ranges = append(a.Ranges, b.Ranges...)
	return a
}

func (a *analyzer) resolveEndpoint(ep syntax.Endpoint) (ir.MatchEnd, ir.PortSet, ir.Family, bool) {
	ports := a.portsOf(ep.Ports)
	if ep.Any {
		return ir.MatchEnd{Any: true}, ports, ir.FamilyUnspec, true
	}
	if ep.Local {
		return ir.MatchEnd{Local: true}, ports, ir.FamilyUnspec, true
	}
	if ep.Addr.Text != "" {
		set := a.addrSet(ep.Addr)
		fam := ir.FamilyUnspec
		if ep.Addr.Family == 4 {
			fam = ir.FamilyV4
		} else if ep.Addr.Family == 6 {
			fam = ir.FamilyV6
		}
		return ir.MatchEnd{Set: set}, ports, fam, true
	}
	if listName(ep.Name) {
		inner := strings.TrimSuffix(strings.TrimPrefix(ep.Name, "("), ")")
		parts := strings.Split(inner, ",")
		var set ir.Set
		var ifaces []string
		fam := ir.FamilyUnspec
		ok := true
		for _, p := range parts {
			p = strings.TrimSpace(p)
			end, _, f, good := a.resolveEndpoint(syntax.Endpoint{Name: p, Ports: syntax.PortLit{Any: true}})
			if !good {
				ok = false
				continue
			}
			ifaces = append(ifaces, end.Ifaces...)
			set = union(set, end.Set)
			if f != ir.FamilyUnspec {
				if fam != ir.FamilyUnspec && fam != f {
					fam = ir.FamilyUnspec
				} else {
					fam = f
				}
			}
		}
		return ir.MatchEnd{Ifaces: ifaces, Set: set}, ports, fam, ok
	}
	if ep.Name == "" {
		return ir.MatchEnd{}, ports, ir.FamilyUnspec, false
	}
	switch a.names[ep.Name] {
	case "iface":
		return ir.MatchEnd{Ifaces: []string{ep.Name}, Set: a.ifaceSet(ep.Name)}, ports, familyOfSet(a.ifaceSet(ep.Name)), true
	case "alias":
		set := a.policy.Aliases[ep.Name]
		return ir.MatchEnd{Set: set}, ports, familyOfSet(set), true
	default:
		a.err(diag.ESemName, ep.Pos, "unknown name %q", ep.Name)
		return ir.MatchEnd{}, ports, ir.FamilyUnspec, false
	}
}

func familyOfSet(s ir.Set) ir.Family {
	v4, v6, mixed := splitFamily(s)
	if mixed {
		return ir.FamilyUnspec
	}
	if !v4.Empty() {
		return ir.FamilyV4
	}
	if !v6.Empty() {
		return ir.FamilyV6
	}
	return ir.FamilyUnspec
}

func (a *analyzer) portsOf(pl syntax.PortLit) ir.PortSet {
	if pl.Any || len(pl.Items) == 0 {
		return ir.PortSet{Any: true}
	}
	var ps ir.PortSet
	for _, it := range pl.Items {
		if it.Lo < 1 || it.Lo > 65535 || it.Hi < 1 || it.Hi > 65535 {
			a.err(diag.ESemPort, it.Pos, "port out of range %d-%d", it.Lo, it.Hi)
			continue
		}
		if it.Lo > it.Hi {
			a.err(diag.ESemRange, it.Pos, "port range low > high")
			continue
		}
		ps.Ranges = append(ps.Ranges, ir.PortRange{Lo: uint16(it.Lo), Hi: uint16(it.Hi)})
	}
	return ps
}

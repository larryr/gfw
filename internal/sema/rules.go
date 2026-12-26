package sema

import (
	"net/netip"

	"larryr/gfw/internal/diag"
	"larryr/gfw/internal/ir"
	"larryr/gfw/internal/syntax"
)

func (a *analyzer) firewall() {
	n := 0
	for _, st := range a.file.FlattenRules() {
		n = a.emitRule(st, n)
	}
}

func (a *analyzer) emitRule(st syntax.FWStmt, n int) int {
	src, sports, sf, sok := a.resolveEndpoint(st.Src)
	dst, dports, df, dok := a.resolveEndpoint(st.Dst)
	if !sok || !dok {
		return n
	}
	if !st.Ports.Any && len(st.Ports.Items) > 0 && dports.Any {
		dports = a.portsOf(st.Ports)
	}
	fam := combineFamily(sf, df)
	if sf != ir.FamilyUnspec && df != ir.FamilyUnspec && sf != df {
		a.err(diag.ESemFamily, st.Pos, "IPv4/IPv6 family mismatch in rule")
		return n
	}
	if protoFamilyConflict(st.Proto, fam) {
		a.err(diag.ESemFamily, st.Pos, "protocol does not match address family")
		return n
	}

	// Split mixed-family alias sets into two IR rules when both ends are unspec-mixed.
	srcV4, srcV6, srcMix := splitMatch(src)
	dstV4, dstV6, dstMix := splitMatch(dst)
	if srcMix || dstMix {
		if protoFamilyConflict(st.Proto, ir.FamilyV4) || protoFamilyConflict(st.Proto, ir.FamilyV6) {
			a.err(diag.ESemFamily, st.Pos, "cannot split mixed-family rule with icmp/icmpv6")
			return n
		}
		if srcMix && dstMix || srcMix && df == ir.FamilyUnspec || dstMix && sf == ir.FamilyUnspec {
			n = a.emitOne(st, n, pick(src, srcV4, ir.FamilyV4), pick(dst, dstV4, ir.FamilyV4), sports, dports, ir.FamilyV4)
			n = a.emitOne(st, n, pick(src, srcV6, ir.FamilyV6), pick(dst, dstV6, ir.FamilyV6), sports, dports, ir.FamilyV6)
			return n
		}
		if srcMix && df == ir.FamilyV4 {
			src = srcV4
			fam = ir.FamilyV4
		} else if srcMix && df == ir.FamilyV6 {
			src = srcV6
			fam = ir.FamilyV6
		} else if dstMix && sf == ir.FamilyV4 {
			dst = dstV4
			fam = ir.FamilyV4
		} else if dstMix && sf == ir.FamilyV6 {
			dst = dstV6
			fam = ir.FamilyV6
		}
	}
	return a.emitOne(st, n, src, dst, sports, dports, fam)
}

func pick(orig, split ir.MatchEnd, fam ir.Family) ir.MatchEnd {
	if orig.Any || orig.Local {
		return orig
	}
	if split.Set.Empty() && len(split.Ifaces) == 0 {
		return orig
	}
	return split
}

func splitMatch(e ir.MatchEnd) (v4, v6 ir.MatchEnd, mixed bool) {
	if e.Any || e.Local {
		return e, e, false
	}
	s4, s6, mix := splitFamily(e.Set)
	v4 = ir.MatchEnd{Ifaces: e.Ifaces, Set: s4, Any: e.Any, Local: e.Local}
	v6 = ir.MatchEnd{Ifaces: e.Ifaces, Set: s6, Any: e.Any, Local: e.Local}
	return v4, v6, mix
}

func combineFamily(a, b ir.Family) ir.Family {
	if a == ir.FamilyUnspec {
		return b
	}
	if b == ir.FamilyUnspec {
		return a
	}
	if a == b {
		return a
	}
	return ir.FamilyUnspec
}

func (a *analyzer) emitOne(st syntax.FWStmt, n int, src, dst ir.MatchEnd, sports, dports ir.PortSet, fam ir.Family) int {
	n++
	r := ir.Rule{
		ID:       "r" + itoa(n),
		File:     st.Pos.File,
		Line:     st.Pos.Line,
		Col:      st.Pos.Col,
		Src:      src,
		Dst:      dst,
		SrcPorts: sports,
		DstPorts: dports,
		Proto:    append([]string{}, st.Proto...),
		Family:   fam,
	}
	switch st.Op {
	case ">":
		r.Action = ir.Allow
		r.Dir = ir.OneWay
	case "<>":
		r.Action = ir.Allow
		r.Dir = ir.TwoWay
	case "/":
		r.Action = ir.Drop
	case "//":
		r.Action = ir.Reject
	}
	if st.SNAT != nil {
		r.SNAT = a.natOf(st.SNAT, true)
	}
	if st.DNAT != nil {
		r.DNAT = a.natOf(st.DNAT, false)
	}
	a.policy.Rules = append(a.policy.Rules, r)
	return n
}

func (a *analyzer) natOf(n *syntax.NATLit, snat bool) *ir.NAT {
	out := &ir.NAT{Masq: n.Masq, Port: n.Port}
	if n.Masq {
		return out
	}
	if n.Host.Addr.Text != "" {
		addr, err := netip.ParseAddr(n.Host.Addr.Text)
		if err != nil {
			a.err(diag.ESemAddr, n.Pos, "invalid NAT address")
			return out
		}
		out.Addr = addr
		return out
	}
	if n.Host.Name != "" {
		if set, ok := a.policy.Aliases[n.Host.Name]; ok && len(set.Hosts) > 0 {
			out.Addr = set.Hosts[0]
			return out
		}
		for _, iface := range a.policy.Interfaces {
			if iface.Name != n.Host.Name {
				continue
			}
			if len(iface.Hosts) > 0 {
				out.Addr = iface.Hosts[0]
				return out
			}
			if len(iface.Prefixes) > 0 {
				out.Addr = iface.Prefixes[0].Addr()
				return out
			}
		}
		a.err(diag.ESemName, n.Pos, "unknown NAT name %q", n.Host.Name)
	}
	return out
}

func (a *analyzer) routes() {
	if a.file.Routes == nil {
		return
	}
	i := 0
	for _, st := range a.file.Routes.Items {
		i++
		rt := ir.Route{ID: "rt" + itoa(i), Dev: st.Dev, Metric: st.Metric}
		if st.Default {
			rt.Dst = netip.MustParsePrefix("0.0.0.0/0")
			rt.Family = ir.FamilyV4
		} else if st.Default6 {
			rt.Dst = netip.MustParsePrefix("::/0")
			rt.Family = ir.FamilyV6
		} else {
			pref, diags := parsePrefix(st.Dst, true)
			a.diags = append(a.diags, diags...)
			rt.Dst = pref
			rt.Family = ir.FamilyOfPrefix(pref)
		}
		if st.Via.Addr.Text != "" {
			addr, err := netip.ParseAddr(st.Via.Addr.Text)
			if err != nil {
				a.err(diag.ESemRoute, st.Pos, "invalid next-hop")
			} else {
				rt.Via = addr
				if rt.Family != ir.FamilyUnspec && ir.FamilyOf(addr) != rt.Family {
					a.err(diag.ESemRoute, st.Pos, "route next-hop family mismatch")
				}
			}
		} else if st.Via.Name != "" {
			if set, ok := a.policy.Aliases[st.Via.Name]; ok && len(set.Hosts) == 1 {
				rt.Via = set.Hosts[0]
			} else if a.names[st.Via.Name] == "iface" {
				if rt.Dev == "" {
					rt.Dev = st.Via.Name
				}
			} else {
				a.err(diag.ESemRoute, st.Pos, "unknown route via %q", st.Via.Name)
			}
		}
		if st.Dev != "" && a.names[st.Dev] != "iface" {
			// device may be a policy iface name
			a.err(diag.ESemRoute, st.Pos, "route dev %q is not an interface", st.Dev)
		}
		a.policy.Routes = append(a.policy.Routes, rt)
	}
}

func (a *analyzer) defaults() {
	if a.file.Defaults == nil {
		return
	}
	for _, st := range a.file.Defaults.Items {
		act := ir.DefaultDrop
		if st.Action == "reject" {
			act = ir.DefaultReject
		}
		switch st.Family {
		case "ipv6":
			a.policy.Defaults.V6 = act
		case "ipv4":
			a.policy.Defaults.V4 = act
		default:
			a.policy.Defaults.V4 = act
			a.policy.Defaults.V6 = act
		}
	}
}

func (a *analyzer) native() {
	seen := map[string]bool{}
	for _, n := range a.file.Native {
		if n.Target != "" && seen[n.Target] {
			a.err(diag.ESynDup, n.Pos, "duplicate native %s section", n.Target)
		}
		seen[n.Target] = true
		switch n.Target {
		case "linux":
			a.policy.Native.Linux = append(a.policy.Native.Linux, n.Lines...)
		case "routeros":
			a.policy.Native.RouterOS = append(a.policy.Native.RouterOS, n.Lines...)
		}
	}
}

func (a *analyzer) qos() {
	if a.file.QoS != nil {
		a.warn(diag.WSemQoS, a.file.QoS.Pos, "qos section is reserved and not lowered yet")
	}
}

func (a *analyzer) mgmt() {
	if a.file.Options == nil {
		return
	}
	for _, st := range a.file.Options.Stmts {
		if st.Mgmt == nil {
			continue
		}
		fl := &ir.Flow{Proto: st.Mgmt.Proto}
		src, sports, sf, _ := a.resolveEndpoint(st.Mgmt.Src)
		dst, dports, df, _ := a.resolveEndpoint(st.Mgmt.Dst)
		if len(src.Set.Hosts) > 0 {
			fl.Src = src.Set.Hosts[0]
		} else if len(src.Set.Prefixes) > 0 {
			p := src.Set.Prefixes[0]
			fl.SrcPref = &p
			fl.Src = p.Addr()
		}
		if dst.Local {
			fl.DstLocal = true
		} else if len(dst.Set.Hosts) > 0 {
			fl.Dst = dst.Set.Hosts[0]
		}
		if !sports.Any && len(sports.Ranges) > 0 {
			fl.SPort = int(sports.Ranges[0].Lo)
		}
		if !dports.Any && len(dports.Ranges) > 0 {
			fl.DPort = int(dports.Ranges[0].Lo)
		}
		fl.Family = combineFamily(sf, df)
		if fl.DstLocal && !fl.Dst.IsValid() {
			for _, iface := range a.policy.Interfaces {
				for _, h := range iface.Hosts {
					if fl.Family == ir.FamilyUnspec || ir.FamilyOf(h) == fl.Family {
						fl.Dst = h
						fl.Family = ir.FamilyOf(h)
						break
					}
				}
				if fl.Dst.IsValid() {
					break
				}
			}
		}
		if fl.SrcPref != nil && fl.SrcPref.IsValid() {
			// Use a host inside the management prefix for the lockout probe.
			fl.Src = fl.SrcPref.Addr().Next()
			if !fl.SrcPref.Contains(fl.Src) {
				fl.Src = fl.SrcPref.Addr()
			}
		}
		a.policy.Options.Mgmt = fl
	}
}

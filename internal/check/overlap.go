package check

import (
	"larryr/gfw/internal/diag"
	"larryr/gfw/internal/ir"
)

func shadowOverlap(p *ir.Policy) diag.List {
	var diags diag.List
	for i := 0; i < len(p.Rules); i++ {
		a := p.Rules[i]
		for j := 0; j < len(p.Rules); j++ {
			if i == j {
				continue
			}
			b := p.Rules[j]
			if a.Family != ir.FamilyUnspec && b.Family != ir.FamilyUnspec && a.Family != b.Family {
				continue
			}
			if !rulesOverlap(a, b) {
				continue
			}
			if a.Action == ir.Allow && (b.Action == ir.Drop || b.Action == ir.Reject) && ruleCovers(b, a) {
				diags = append(diags, diag.Warnf(diag.WSemShadow, spanOf(a),
					"allow %s is completely covered by deny %s", a.ID, b.ID))
			}
			if a.Action == ir.Allow && b.Action == ir.Allow && ruleCovers(b, a) && !ruleCovers(a, b) && a.SNAT == nil && b.SNAT == nil && a.DNAT == nil && b.DNAT == nil {
				diags = append(diags, diag.Warnf(diag.WSemShadow, spanOf(a),
					"allow %s is redundant; covered by %s", a.ID, b.ID))
			}
			if i < j && a.Action != b.Action && a.Action == ir.Allow && b.Action == ir.Allow {
				// unreachable
			}
			if i < j && overlapDifferent(a, b) {
				diags = append(diags, diag.Warnf(diag.WSemOverlap, spanOf(b),
					"rules %s and %s overlap with different actions", a.ID, b.ID))
			}
		}
	}
	return uniqueWarn(diags)
}

func overlapDifferent(a, b ir.Rule) bool {
	if a.Action == b.Action {
		return false
	}
	// deny vs allow is deny-priority, not an overlap warning by itself
	if (a.Action == ir.Allow) != (b.Action == ir.Allow) {
		return false
	}
	return a.Action != b.Action
}

func rulesOverlap(a, b ir.Rule) bool {
	if !endOverlap(a.Src, b.Src) || !endOverlap(a.Dst, b.Dst) {
		return false
	}
	if !a.SrcPorts.Overlaps(b.SrcPorts) || !a.DstPorts.Overlaps(b.DstPorts) {
		return false
	}
	return ir.ProtoOverlap(a.Proto, b.Proto)
}

func ruleCovers(broad, narrow ir.Rule) bool {
	if !endCovers(broad.Src, narrow.Src) || !endCovers(broad.Dst, narrow.Dst) {
		return false
	}
	if !broad.SrcPorts.Covers(narrow.SrcPorts) || !broad.DstPorts.Covers(narrow.DstPorts) {
		return false
	}
	return ir.ProtoCovers(broad.Proto, narrow.Proto)
}

func endOverlap(a, b ir.MatchEnd) bool {
	if a.Any || b.Any {
		return true
	}
	if a.Local && b.Local {
		return true
	}
	if a.Local || b.Local {
		return false
	}
	if ifaceOverlapNames(a.Ifaces, b.Ifaces) {
		return true
	}
	if !a.Set.Empty() && !b.Set.Empty() {
		return a.Set.Overlaps(b.Set)
	}
	if len(a.Ifaces) > 0 && !b.Set.Empty() {
		return a.Set.Overlaps(b.Set) || a.Set.Empty()
	}
	if len(b.Ifaces) > 0 && !a.Set.Empty() {
		return b.Set.Overlaps(a.Set) || b.Set.Empty()
	}
	return len(a.Ifaces) == 0 && len(b.Ifaces) == 0
}

func endCovers(broad, narrow ir.MatchEnd) bool {
	if broad.Any {
		return true
	}
	if narrow.Any {
		return false
	}
	if broad.Local {
		return narrow.Local
	}
	if narrow.Local {
		return false
	}
	if len(broad.Ifaces) > 0 && len(narrow.Ifaces) > 0 {
		return namesCover(broad.Ifaces, narrow.Ifaces) && (broad.Set.Empty() || narrow.Set.Empty() || broad.Set.Covers(narrow.Set))
	}
	if !broad.Set.Empty() && !narrow.Set.Empty() {
		return broad.Set.Covers(narrow.Set)
	}
	if len(broad.Ifaces) > 0 && !narrow.Set.Empty() {
		return broad.Set.Covers(narrow.Set)
	}
	return false
}

func ifaceOverlapNames(a, b []string) bool {
	for _, x := range a {
		for _, y := range b {
			if x == y {
				return true
			}
		}
	}
	return false
}

func namesCover(broad, narrow []string) bool {
	for _, n := range narrow {
		ok := false
		for _, b := range broad {
			if b == n {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

func uniqueWarn(in diag.List) diag.List {
	seen := map[string]bool{}
	var out diag.List
	for _, d := range in {
		k := d.Code + d.Message
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, d)
	}
	return out
}

func natChecks(p *ir.Policy) diag.List {
	var diags diag.List
	for i := 0; i < len(p.Rules); i++ {
		a := p.Rules[i]
		if a.DNAT != nil {
			if !dnatReachable(p, a) {
				diags = append(diags, diag.Warnf(diag.WSemDNAT, spanOf(a),
					"DNAT %s match may never hit a local/interface address", a.ID))
			}
			for j := i + 1; j < len(p.Rules); j++ {
				b := p.Rules[j]
				if b.DNAT == nil {
					continue
				}
				if rulesOverlap(a, b) && !sameNAT(a.DNAT, b.DNAT) {
					diags = append(diags, diag.Errorf(diag.ESemNATConflict, spanOf(b),
						"DNAT %s conflicts with %s", b.ID, a.ID))
				}
			}
		}
		if a.SNAT != nil {
			for j := i + 1; j < len(p.Rules); j++ {
				b := p.Rules[j]
				if b.SNAT == nil {
					continue
				}
				if rulesOverlap(a, b) && !sameNAT(a.SNAT, b.SNAT) {
					diags = append(diags, diag.Warnf(diag.WSemNAT, spanOf(b),
						"SNAT %s overlaps %s with a different translation", b.ID, a.ID))
				}
			}
		}
	}
	return diags
}

func sameNAT(a, b *ir.NAT) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Masq == b.Masq && a.Addr == b.Addr && a.Port == b.Port
}

func dnatReachable(p *ir.Policy, r ir.Rule) bool {
	// If dest match is local or an interface, reachable.
	if r.Dst.Local || r.Dst.Any || len(r.Dst.Ifaces) > 0 {
		return true
	}
	for _, h := range r.Dst.Set.Hosts {
		for _, iface := range p.Interfaces {
			for _, pref := range iface.Prefixes {
				if pref.Contains(h) || pref.Addr() == h {
					return true
				}
			}
		}
	}
	for _, pref := range r.Dst.Set.Prefixes {
		for _, iface := range p.Interfaces {
			for _, ip := range iface.Prefixes {
				if ip.Overlaps(pref) {
					return true
				}
			}
		}
	}
	// DNAT public address often is the router WAN alias, not in dest match.
	return r.Dst.Set.Empty()
}

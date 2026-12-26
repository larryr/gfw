// Package check runs safety and consistency checks on IR.
package check

import (
	"net/netip"

	"larryr/gfw/internal/diag"
	"larryr/gfw/internal/ir"
)

// Run executes shadow/overlap/NAT/lockout/unused checks.
func Run(p *ir.Policy) diag.List {
	if p == nil {
		return nil
	}
	var diags diag.List
	diags = append(diags, ifaceOverlap(p)...)
	diags = append(diags, shadowOverlap(p)...)
	diags = append(diags, natChecks(p)...)
	diags = append(diags, unused(p)...)
	diags = append(diags, lockout(p)...)
	return diags
}

func spanOf(r ir.Rule) diag.Span {
	return diag.Span{File: r.File, Line: r.Line, Col: r.Col}
}

func ifaceOverlap(p *ir.Policy) diag.List {
	var diags diag.List
	for i := 0; i < len(p.Interfaces); i++ {
		a := p.Interfaces[i]
		if a.Ignore {
			continue
		}
		for j := i + 1; j < len(p.Interfaces); j++ {
			b := p.Interfaces[j]
			if b.Ignore {
				continue
			}
			for _, pa := range a.Prefixes {
				for _, pb := range b.Prefixes {
					if ir.FamilyOfPrefix(pa) != ir.FamilyOfPrefix(pb) {
						continue
					}
					if pa.Overlaps(pb) {
						diags = append(diags, diag.Errorf(diag.ESemIfOverlap, diag.Span{File: "", Line: 1, Col: 1},
							"interfaces %s and %s overlap on %s and %s", a.Name, b.Name, pa, pb))
					}
				}
			}
		}
	}
	return diags
}

func unused(p *ir.Policy) diag.List {
	usedAlias := map[string]bool{}
	usedIface := map[string]bool{}
	for _, r := range p.Rules {
		for _, n := range r.Src.Ifaces {
			usedIface[n] = true
		}
		for _, n := range r.Dst.Ifaces {
			usedIface[n] = true
		}
	}
	for _, rt := range p.Routes {
		if rt.Dev != "" {
			usedIface[rt.Dev] = true
		}
	}
	// aliases: mark used if any rule set equals or contains the alias hosts
	for name, set := range p.Aliases {
		for _, r := range p.Rules {
			if setUsed(r.Src.Set, set) || setUsed(r.Dst.Set, set) {
				usedAlias[name] = true
			}
		}
		if p.Options.Mgmt != nil {
			usedAlias[name] = usedAlias[name] || set.Contains(p.Options.Mgmt.Src) || set.Contains(p.Options.Mgmt.Dst)
		}
	}
	var diags diag.List
	for name := range p.Aliases {
		if !usedAlias[name] {
			diags = append(diags, diag.Warnf(diag.WSemUnused, diag.Span{Line: 1, Col: 1},
				"unused alias %q", name))
		}
	}
	for _, iface := range p.Interfaces {
		if !usedIface[iface.Name] && !iface.Ignore {
			diags = append(diags, diag.Warnf(diag.WSemUnused, diag.Span{Line: 1, Col: 1},
				"unreferenced interface %q", iface.Name))
		}
	}
	return diags
}

func setUsed(rule, alias ir.Set) bool {
	if alias.Empty() || rule.Empty() {
		return false
	}
	return rule.Overlaps(alias)
}

func lockout(p *ir.Policy) diag.List {
	if p.Options.Mgmt == nil {
		return diag.List{diag.Warnf(diag.WSemNoMgmt, diag.Span{Line: 1, Col: 1},
			"options.mgmt is unset; lockout guard skipped")}
	}
	m := p.Options.Mgmt
	pkt := ir.Packet{
		Family:  m.Family,
		Src:     m.Src,
		Dst:     m.Dst,
		SPort:   m.SPort,
		DPort:   m.DPort,
		Proto:   m.Proto,
		CTState: "new",
	}
	if pkt.SPort == 0 {
		pkt.SPort = 54321
	}
	if pkt.Proto == "" {
		pkt.Proto = "tcp"
	}
	tr := ir.Eval(p, pkt)
	if tr.Verdict == "drop" || tr.Verdict == "reject" {
		return diag.List{diag.Errorf(diag.ESemLockout, diag.Span{Line: 1, Col: 1},
			"management flow %s -> %s would be %s", addrOr(m.Src), addrOr(m.Dst), tr.Verdict)}
	}
	return nil
}

func addrOr(a netip.Addr) string {
	if a.IsValid() {
		return a.String()
	}
	return "?"
}

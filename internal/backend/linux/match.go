package linux

import (
	"fmt"
	"strings"

	"larryr/gfw/internal/backend"
	"larryr/gfw/internal/ir"
)

type dirSwap struct {
	rule    ir.Rule
	reverse bool
}

func expandDirs(r ir.Rule) []dirSwap {
	out := []dirSwap{{rule: r}}
	if r.Dir == ir.TwoWay && r.DNAT == nil {
		out = append(out, dirSwap{rule: r, reverse: true})
	}
	return out
}

func matchExpr(p *ir.Policy, d dirSwap, path string) string {
	r := d.rule
	src, dst := r.Src, r.Dst
	sports, dports := r.SrcPorts, r.DstPorts
	if d.reverse {
		src, dst = r.Dst, r.Src
		sports, dports = r.DstPorts, r.SrcPorts
	}
	var parts []string
	if r.Family == ir.FamilyV4 {
		parts = append(parts, "meta nfproto ipv4")
	} else if r.Family == ir.FamilyV6 {
		parts = append(parts, "meta nfproto ipv6")
	}
	parts = append(parts, ifaceMatch(p, src, path, true)...)
	parts = append(parts, ifaceMatch(p, dst, path, false)...)
	parts = append(parts, addrMatch(r.Family, src, true)...)
	parts = append(parts, addrMatch(r.Family, dst, false)...)
	needPorts := (!sports.Any && len(sports.Ranges) > 0) || (!dports.Any && len(dports.Ranges) > 0)
	if !needPorts {
		parts = append(parts, protoMatch(r.Family, r.Proto)...)
	} else if len(r.Proto) == 0 {
		parts = append(parts, protoMatch(r.Family, r.Proto)...)
	} else if len(r.Proto) != 1 || (r.Proto[0] != "tcp" && r.Proto[0] != "udp") {
		parts = append(parts, protoMatch(r.Family, r.Proto)...)
	}
	parts = append(parts, portMatch(r.Proto, sports, true)...)
	parts = append(parts, portMatch(r.Proto, dports, false)...)
	return strings.Join(parts, " ")
}

func ifaceMatch(p *ir.Policy, e ir.MatchEnd, path string, src bool) []string {
	if len(e.Ifaces) == 0 {
		return nil
	}
	var names []string
	for _, n := range e.Ifaces {
		if iface := backend.FindIface(p, n); iface != nil {
			names = append(names, backend.LinuxDev(*iface))
		} else {
			names = append(names, n)
		}
	}
	key := "iifname"
	if !src {
		key = "oifname"
	}
	// input has no meaningful oif; output has no meaningful iif.
	if path == "input" && !src {
		return nil
	}
	if path == "output" && src {
		return nil
	}
	return []string{key + " " + setOrAtom(quoteAll(names))}
}

func addrMatch(fam ir.Family, e ir.MatchEnd, src bool) []string {
	if e.Any || e.Local || len(e.Ifaces) > 0 {
		if e.Local && src {
			return []string{"fib saddr type local"}
		}
		if e.Local && !src {
			return []string{"fib daddr type local"}
		}
		return nil
	}
	if e.Set.Empty() {
		return nil
	}
	sel := "saddr"
	if !src {
		sel = "daddr"
	}
	kw := "ip"
	if fam == ir.FamilyV6 || setIsV6(e.Set) {
		kw = "ip6"
	}
	return []string{kw + " " + sel + " " + formatSet(e.Set)}
}

func protoMatch(fam ir.Family, protos []string) []string {
	if len(protos) == 0 {
		return nil
	}
	var mapped []string
	for _, p := range protos {
		switch p {
		case "icmpv6", "ipv6-icmp":
			mapped = append(mapped, "ipv6-icmp")
		default:
			mapped = append(mapped, p)
		}
	}
	if len(mapped) == 1 {
		switch mapped[0] {
		case "tcp", "udp":
			return []string{"meta l4proto " + mapped[0]}
		case "icmp":
			return []string{"ip protocol icmp"}
		case "ipv6-icmp":
			return []string{"meta l4proto ipv6-icmp"}
		}
	}
	return []string{"meta l4proto " + setOrAtom(mapped)}
}

func portMatch(protos []string, ps ir.PortSet, src bool) []string {
	if ps.Any || len(ps.Ranges) == 0 {
		return nil
	}
	field := "dport"
	if src {
		field = "sport"
	}
	list := formatPorts(ps)
	if len(protos) == 1 && (protos[0] == "tcp" || protos[0] == "udp") {
		return []string{protos[0] + " " + field + " " + list}
	}
	// Ports without a single L4 proto: match tcp/udp th ports.
	return []string{"meta l4proto { tcp, udp } th " + field + " " + list}
}

func formatPorts(ps ir.PortSet) string {
	var parts []string
	for _, r := range ps.Ranges {
		if r.Lo == r.Hi {
			parts = append(parts, fmt.Sprintf("%d", r.Lo))
		} else {
			parts = append(parts, fmt.Sprintf("%d-%d", r.Lo, r.Hi))
		}
	}
	return setOrAtom(parts)
}

func formatSet(s ir.Set) string {
	var parts []string
	for _, h := range s.Hosts {
		parts = append(parts, h.String())
	}
	for _, p := range s.Prefixes {
		parts = append(parts, p.String())
	}
	for _, r := range s.Ranges {
		parts = append(parts, r.From.String()+"-"+r.To.String())
	}
	return setOrAtom(parts)
}

func setOrAtom(parts []string) string {
	if len(parts) == 1 {
		return parts[0]
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

func quoteAll(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = backend.Quote(n)
	}
	return out
}

func setIsV6(s ir.Set) bool {
	for _, h := range s.Hosts {
		if h.Is6() {
			return true
		}
	}
	for _, p := range s.Prefixes {
		if p.Addr().Is6() {
			return true
		}
	}
	for _, r := range s.Ranges {
		if r.From.Is6() {
			return true
		}
	}
	return false
}

func actionStmt(p *ir.Policy, r ir.Rule) string {
	var b strings.Builder
	if p.Options.Logging {
		fmt.Fprintf(&b, "log prefix \"gfw %s \" ", r.ID)
	}
	switch r.Action {
	case ir.Drop:
		b.WriteString("drop")
	case ir.Reject:
		b.WriteString("reject")
	default:
		b.WriteString("accept")
	}
	return b.String()
}

package mikrotik

import (
	"fmt"
	"strings"

	"larryr/gfw/internal/backend"
	"larryr/gfw/internal/ir"
)

func writeNAT(b *strings.Builder, p *ir.Policy) {
	b.WriteString("# --- NAT (IPv4; IPv6 NAT is matrix no) ---\n")
	for _, r := range p.Rules {
		if r.Family == ir.FamilyV6 {
			continue
		}
		if r.DNAT != nil {
			fmt.Fprintf(b, "# %s\n", backend.RuleComment(r))
			fmt.Fprintf(b, "/ip firewall nat add chain=dstnat %s action=dst-nat to-addresses=%s%s comment=\"gfw:%s-dnat\"\n",
				natMatch(p, r, true), dnatAddr(p, r), dnatPort(r), r.ID)
		}
		if r.SNAT != nil {
			fmt.Fprintf(b, "# %s\n", backend.RuleComment(r))
			if r.SNAT.Masq {
				fmt.Fprintf(b, "/ip firewall nat add chain=srcnat %s action=masquerade comment=\"gfw:%s-snat\"\n",
					natMatch(p, r, false), r.ID)
			} else {
				to := r.SNAT.Addr.String()
				extra := ""
				if r.SNAT.Port != 0 {
					extra = fmt.Sprintf(" to-ports=%d", r.SNAT.Port)
				}
				fmt.Fprintf(b, "/ip firewall nat add chain=srcnat %s action=src-nat to-addresses=%s%s comment=\"gfw:%s-snat\"\n",
					natMatch(p, r, false), to, extra, r.ID)
			}
		}
	}
	b.WriteByte('\n')
}

func dnatAddr(p *ir.Policy, r ir.Rule) string {
	if h := backend.FirstHost(r.Dst); h.IsValid() {
		return h.String()
	}
	if len(r.Dst.Ifaces) > 0 {
		if iface := backend.FindIface(p, r.Dst.Ifaces[0]); iface != nil {
			if h := backend.IfaceHost(*iface, ir.FamilyV4); h.IsValid() {
				return h.String()
			}
		}
	}
	return "0.0.0.0"
}

func dnatPort(r ir.Rule) string {
	if !r.DstPorts.Any && len(r.DstPorts.Ranges) == 1 && r.DstPorts.Ranges[0].Lo == r.DstPorts.Ranges[0].Hi {
		return fmt.Sprintf(" to-ports=%d", r.DstPorts.Ranges[0].Lo)
	}
	if r.DNAT != nil && r.DNAT.Port != 0 {
		return fmt.Sprintf(" to-ports=%d", r.DNAT.Port)
	}
	return ""
}

func natMatch(p *ir.Policy, r ir.Rule, dnat bool) string {
	var parts []string
	parts = append(parts, rosIfaces(p, r.Src, true)...)
	if !dnat {
		parts = append(parts, rosIfaces(p, r.Dst, false)...)
	}
	parts = append(parts, rosAddrs(r, r.Src, true)...)
	if dnat && r.DNAT != nil && r.DNAT.Addr.IsValid() {
		parts = append(parts, "dst-address="+r.DNAT.Addr.String())
	} else if !dnat {
		parts = append(parts, rosAddrs(r, r.Dst, false)...)
	}
	parts = append(parts, rosProto(r)...)
	if dnat && r.DNAT != nil && r.DNAT.Port != 0 {
		parts = append(parts, fmt.Sprintf("dst-port=%d", r.DNAT.Port))
	} else {
		parts = append(parts, rosPorts(r.DstPorts, false)...)
	}
	parts = append(parts, rosPorts(r.SrcPorts, true)...)
	return strings.Join(parts, " ")
}

func writeFilter(b *strings.Builder, p *ir.Policy) {
	b.WriteString("# --- filter: deny, then allow, then established, then default ---\n")
	writeFilterFamily(b, p, false)
	writeFilterFamily(b, p, true)
}

func writeFilterFamily(b *strings.Builder, p *ir.Policy, v6 bool) {
	path := "/ip firewall filter"
	fam := ir.FamilyV4
	if v6 {
		path = "/ipv6 firewall filter"
		fam = ir.FamilyV6
	}
	if p.Options.DefaultRules {
		for _, chain := range []string{"input", "output", "forward"} {
			fmt.Fprintf(b, "%s add chain=%s connection-state=invalid action=drop comment=\"gfw:invalid-%s\"\n", path, chain, chain)
		}
		if v6 {
			for _, chain := range []string{"input", "output", "forward"} {
				fmt.Fprintf(b, "%s add chain=%s protocol=icmpv6 icmp-options=133:0-255 action=accept comment=\"gfw:nd-rs-%s\"\n", path, chain, chain)
				fmt.Fprintf(b, "%s add chain=%s protocol=icmpv6 icmp-options=134:0-255 action=accept comment=\"gfw:nd-ra-%s\"\n", path, chain, chain)
				fmt.Fprintf(b, "%s add chain=%s protocol=icmpv6 icmp-options=135:0-255 action=accept comment=\"gfw:nd-ns-%s\"\n", path, chain, chain)
				fmt.Fprintf(b, "%s add chain=%s protocol=icmpv6 icmp-options=136:0-255 action=accept comment=\"gfw:nd-na-%s\"\n", path, chain, chain)
			}
		}
	}
	writeIgnoreROS(b, p, path)
	emitROSRules(b, p, path, fam, true)
	emitROSRules(b, p, path, fam, false)
	if p.Options.Established {
		for _, chain := range []string{"input", "output", "forward"} {
			fmt.Fprintf(b, "%s add chain=%s connection-state=established,related action=accept comment=\"gfw:est-%s\"\n", path, chain, chain)
		}
	}
	act := p.Defaults.V4
	if v6 {
		act = p.Defaults.V6
	}
	verb := "drop"
	if act == ir.DefaultReject {
		verb = "reject"
	}
	for _, chain := range []string{"input", "output", "forward"} {
		log := ""
		if p.Options.Logging {
			log = " log=yes log-prefix=\"gfw\""
		}
		fmt.Fprintf(b, "%s add chain=%s action=%s%s comment=\"gfw:default\"\n", path, chain, verb, log)
	}
	b.WriteByte('\n')
}

func writeIgnoreROS(b *strings.Builder, p *ir.Policy, path string) {
	for _, iface := range p.Interfaces {
		if !iface.Ignore {
			continue
		}
		dev := backend.ROSDev(iface)
		fmt.Fprintf(b, "%s add chain=input in-interface=%s action=accept comment=\"gfw:ignore-%s\"\n", path, dev, iface.Name)
		fmt.Fprintf(b, "%s add chain=forward in-interface=%s action=accept comment=\"gfw:ignore-%s\"\n", path, dev, iface.Name)
		fmt.Fprintf(b, "%s add chain=output out-interface=%s action=accept comment=\"gfw:ignore-%s\"\n", path, dev, iface.Name)
	}
}

func emitROSRules(b *strings.Builder, p *ir.Policy, path string, fam ir.Family, deny bool) {
	for _, r := range p.Rules {
		isDeny := r.Action == ir.Drop || r.Action == ir.Reject
		if isDeny != deny {
			continue
		}
		if r.Family != ir.FamilyUnspec && r.Family != fam {
			continue
		}
		if !protoFitsFamily(r.Proto, fam) {
			continue
		}
		dirs := []bool{false}
		if r.Dir == ir.TwoWay && r.DNAT == nil {
			dirs = append(dirs, true)
		}
		for _, rev := range dirs {
			src, dst := r.Src, r.Dst
			sp, dp := r.SrcPorts, r.DstPorts
			if rev {
				src, dst = r.Dst, r.Src
				sp, dp = r.DstPorts, r.SrcPorts
			}
			tmp := r
			tmp.Src, tmp.Dst = src, dst
			tmp.SrcPorts, tmp.DstPorts = sp, dp
			for _, chain := range backend.RulePaths(tmp) {
				fmt.Fprintf(b, "# %s\n", backend.RuleComment(r))
				match := rosRuleMatch(p, tmp, chain)
				fmt.Fprintf(b, "%s add chain=%s %s action=%s%s comment=\"gfw:%s\"\n",
					path, chain, match, rosAction(r), rosLog(p), r.ID)
			}
		}
	}
}

func rosAction(r ir.Rule) string {
	switch r.Action {
	case ir.Drop:
		return "drop"
	case ir.Reject:
		return "reject"
	}
	return "accept"
}

func rosLog(p *ir.Policy) string {
	if p.Options.Logging {
		return " log=yes log-prefix=\"gfw\""
	}
	return ""
}

func rosRuleMatch(p *ir.Policy, r ir.Rule, chain string) string {
	var parts []string
	if chain != "output" {
		parts = append(parts, rosIfaces(p, r.Src, true)...)
	}
	if chain != "input" {
		parts = append(parts, rosIfaces(p, r.Dst, false)...)
	}
	parts = append(parts, rosAddrs(r, r.Src, true)...)
	parts = append(parts, rosAddrs(r, r.Dst, false)...)
	parts = append(parts, rosProto(r)...)
	parts = append(parts, rosPorts(r.SrcPorts, true)...)
	parts = append(parts, rosPorts(r.DstPorts, false)...)
	return strings.Join(parts, " ")
}

func rosIfaces(p *ir.Policy, e ir.MatchEnd, src bool) []string {
	if len(e.Ifaces) == 0 {
		return nil
	}
	var names []string
	for _, n := range e.Ifaces {
		if iface := backend.FindIface(p, n); iface != nil {
			names = append(names, backend.ROSDev(*iface))
		} else {
			names = append(names, n)
		}
	}
	key := "in-interface"
	if !src {
		key = "out-interface"
	}
	if len(names) == 1 {
		return []string{key + "=" + names[0]}
	}
	return []string{key + "-list=" + strings.Join(names, ",")}
}

func rosAddrs(r ir.Rule, e ir.MatchEnd, src bool) []string {
	if e.Any || len(e.Ifaces) > 0 {
		return nil
	}
	key := "src-address"
	if !src {
		key = "dst-address"
	}
	if e.Local {
		// local is implied by input/output chain selection; still pin family hosts when unique
		return nil
	}
	if e.Set.Empty() {
		return nil
	}
	n := len(e.Set.Hosts) + len(e.Set.Prefixes) + len(e.Set.Ranges)
	if n == 1 {
		if len(e.Set.Hosts) == 1 {
			return []string{key + "=" + e.Set.Hosts[0].String()}
		}
		if len(e.Set.Prefixes) == 1 {
			return []string{key + "=" + e.Set.Prefixes[0].String()}
		}
		if len(e.Set.Ranges) == 1 {
			return []string{key + "=" + e.Set.Ranges[0].From.String() + "-" + e.Set.Ranges[0].To.String()}
		}
	}
	listKey := "src-address-list"
	if !src {
		listKey = "dst-address-list"
	}
	return []string{listKey + "=" + listName(r, src)}
}

func listName(r ir.Rule, src bool) string {
	if src {
		return "gfw_" + r.ID + "_src"
	}
	return "gfw_" + r.ID + "_dst"
}

func protoFitsFamily(protos []string, fam ir.Family) bool {
	for _, p := range protos {
		if (p == "icmpv6" || p == "ipv6-icmp") && fam == ir.FamilyV4 {
			return false
		}
		if p == "icmp" && fam == ir.FamilyV6 {
			return false
		}
	}
	return true
}

func rosProto(r ir.Rule) []string {
	if len(r.Proto) == 0 {
		return nil
	}
	p := r.Proto[0]
	if p == "icmpv6" || p == "ipv6-icmp" {
		p = "icmpv6"
	}
	if len(r.Proto) == 1 {
		return []string{"protocol=" + p}
	}
	return []string{"protocol=" + strings.Join(r.Proto, ",")}
}

func rosPorts(ps ir.PortSet, src bool) []string {
	list := backend.PortList(ps)
	if list == "" {
		return nil
	}
	if src {
		return []string{"src-port=" + list}
	}
	return []string{"dst-port=" + list}
}

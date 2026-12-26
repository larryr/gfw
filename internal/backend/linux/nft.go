package linux

import (
	"fmt"
	"strings"

	"larryr/gfw/internal/backend"
	"larryr/gfw/internal/ir"
)

func emitNFT(p *ir.Policy) string {
	var b strings.Builder
	b.WriteString(backend.Header("linux", p) + "\n")
	b.WriteString("# Atomic replace of gfw-owned tables. Apply with: nft -f gfw.nft\n")
	b.WriteString("# Minimum nft: 0.9+ (destroy table). Filter uses inet for dual-stack.\n")
	b.WriteString("destroy table inet gfw_filter\n")
	b.WriteString("destroy table ip gfw_nat\n")
	b.WriteString("destroy table ip6 gfw_nat\n\n")
	writeFilter(&b, p)
	writeNAT(&b, p)
	if len(p.Native.Linux) > 0 {
		b.WriteString("\n# native linux passthrough (opaque; operator-supplied nft text)\n")
		for _, ln := range p.Native.Linux {
			b.WriteString(ln)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func writeFilter(b *strings.Builder, p *ir.Policy) {
	b.WriteString("table inet gfw_filter {\n")
	writeSets(b, p)
	for _, path := range []string{"input", "output", "forward"} {
		writeChain(b, p, path)
	}
	if len(p.Native.Linux) > 0 {
		b.WriteString("\n	# documented native landing chain (rules may also appear after this table)\n")
		b.WriteString("	chain gfw_native {\n")
		b.WriteString("	}\n")
	}
	b.WriteString("}\n")
}

func writeSets(b *strings.Builder, p *ir.Policy) {
	for _, name := range backend.SortedAliasNames(p) {
		v4, v6 := backend.SplitSet(p.Aliases[name])
		if !v4.Empty() {
			fmt.Fprintf(b, "	set a4_%s {\n		type ipv4_addr\n		flags interval\n		elements = { %s }\n	}\n",
				sanitize(name), setElements(v4))
		}
		if !v6.Empty() {
			fmt.Fprintf(b, "	set a6_%s {\n		type ipv6_addr\n		flags interval\n		elements = { %s }\n	}\n",
				sanitize(name), setElements(v6))
		}
	}
}

func setElements(s ir.Set) string {
	var parts []string
	for _, h := range s.Hosts {
		parts = append(parts, h.String())
	}
	for _, pref := range s.Prefixes {
		parts = append(parts, pref.String())
	}
	for _, r := range s.Ranges {
		parts = append(parts, r.From.String()+"-"+r.To.String())
	}
	return strings.Join(parts, ", ")
}

func sanitize(name string) string {
	var b strings.Builder
	for _, c := range name {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' {
			b.WriteRune(c)
		} else {
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "anon"
	}
	return b.String()
}

func writeChain(b *strings.Builder, p *ir.Policy, path string) {
	fmt.Fprintf(b, "	chain %s {\n", path)
	fmt.Fprintf(b, "		type filter hook %s priority 0; policy drop;\n", path)
	if p.Options.DefaultRules {
		b.WriteString("		ct state invalid drop\n")
		if path == "input" {
			b.WriteString("		iifname \"lo\" accept\n")
		}
		if path == "output" {
			b.WriteString("		oifname \"lo\" accept\n")
		}
		// IPv6 ND uses link-local addresses; default drop would break DAD and forwarding.
		b.WriteString("		meta l4proto ipv6-icmp icmpv6 type { nd-neighbor-solicit, nd-neighbor-advert, nd-router-solicit, nd-router-advert } accept\n")
	}
	writeIgnore(b, p, path)
	// Deny before allow so first-match implements Mignis deny-priority.
	writeRules(b, p, path, true)
	writeRules(b, p, path, false)
	if p.Options.Established {
		b.WriteString("		ct state established,related accept\n")
	}
	writeDefault(b, p, path)
	b.WriteString("	}\n")
}

func writeIgnore(b *strings.Builder, p *ir.Policy, path string) {
	for _, iface := range p.Interfaces {
		if !iface.Ignore {
			continue
		}
		dev := backend.Quote(backend.LinuxDev(iface))
		switch path {
		case "input":
			fmt.Fprintf(b, "		iifname %s accept # ignore %s\n", dev, iface.Name)
		case "output":
			fmt.Fprintf(b, "		oifname %s accept # ignore %s\n", dev, iface.Name)
		case "forward":
			fmt.Fprintf(b, "		iifname %s accept # ignore %s\n", dev, iface.Name)
			fmt.Fprintf(b, "		oifname %s accept # ignore %s\n", dev, iface.Name)
		}
	}
}

func writeRules(b *strings.Builder, p *ir.Policy, path string, deny bool) {
	for _, r := range p.Rules {
		isDeny := r.Action == ir.Drop || r.Action == ir.Reject
		if isDeny != deny {
			continue
		}
		if r.DNAT != nil && r.Action == ir.Allow {
			// Filter matches the post-DNAT destination (rule dest).
		}
		for _, d := range expandDirs(r) {
			if !pathApplies(d, path) {
				continue
			}
			m := matchExpr(p, d, path)
			fmt.Fprintf(b, "		# %s\n", backend.RuleComment(r))
			if d.reverse {
				fmt.Fprintf(b, "		# reverse of %s\n", r.ID)
			}
			if m == "" {
				fmt.Fprintf(b, "		%s\n", actionStmt(p, r))
			} else {
				fmt.Fprintf(b, "		%s %s\n", m, actionStmt(p, r))
			}
		}
	}
}

func pathApplies(d dirSwap, path string) bool {
	r := d.rule
	if d.reverse {
		r.Src, r.Dst = r.Dst, r.Src
	}
	for _, pth := range backend.RulePaths(r) {
		if pth == path {
			return true
		}
	}
	return false
}

func writeDefault(b *strings.Builder, p *ir.Policy, path string) {
	v4, v6 := p.Defaults.V4, p.Defaults.V6
	emit := func(fam string, act ir.DefaultAction) {
		verb := "drop"
		if act == ir.DefaultReject {
			verb = "reject"
		}
		if p.Options.Logging {
			fmt.Fprintf(b, "		meta nfproto %s log prefix \"gfw default \" %s # default %s %s\n", fam, verb, path, verb)
			return
		}
		fmt.Fprintf(b, "		meta nfproto %s %s # default %s %s\n", fam, verb, path, verb)
	}
	emit("ipv4", v4)
	emit("ipv6", v6)
}

func writeNAT(b *strings.Builder, p *ir.Policy) {
	var dnat, snat []ir.Rule
	for _, r := range p.Rules {
		if r.Family == ir.FamilyV6 {
			continue
		}
		if r.DNAT != nil {
			dnat = append(dnat, r)
		}
		if r.SNAT != nil {
			snat = append(snat, r)
		}
	}
	b.WriteString("\ntable ip gfw_nat {\n")
	b.WriteString("	chain prerouting {\n")
	b.WriteString("		type nat hook prerouting priority -100; policy accept;\n")
	for _, r := range dnat {
		fmt.Fprintf(b, "		# %s\n", backend.RuleComment(r))
		fmt.Fprintf(b, "		%s\n", dnatStmt(p, r))
	}
	b.WriteString("	}\n")
	b.WriteString("	chain postrouting {\n")
	b.WriteString("		type nat hook postrouting priority 100; policy accept;\n")
	for _, r := range snat {
		fmt.Fprintf(b, "		# %s\n", backend.RuleComment(r))
		fmt.Fprintf(b, "		%s\n", snatStmt(p, r))
	}
	b.WriteString("	}\n")
	b.WriteString("}\n")
}

func dnatStmt(p *ir.Policy, r ir.Rule) string {
	d := dirSwap{rule: r}
	// DNAT matches original dest (public address/port), not the translated host.
	var parts []string
	parts = append(parts, ifaceMatch(p, r.Src, "forward", true)...)
	if r.DNAT != nil && r.DNAT.Addr.IsValid() {
		parts = append(parts, "ip daddr "+r.DNAT.Addr.String())
	}
	parts = append(parts, protoMatch(r.Family, r.Proto)...)
	if r.DNAT != nil && r.DNAT.Port != 0 {
		proto := "tcp"
		if len(r.Proto) == 1 {
			proto = r.Proto[0]
		}
		if proto == "tcp" || proto == "udp" {
			parts = append(parts, fmt.Sprintf("%s dport %d", proto, r.DNAT.Port))
		}
	} else {
		parts = append(parts, portMatch(r.Proto, r.DstPorts, false)...)
	}
	to := backend.FirstHost(r.Dst)
	if !to.IsValid() && len(r.Dst.Ifaces) > 0 {
		if iface := backend.FindIface(p, r.Dst.Ifaces[0]); iface != nil {
			to = backend.IfaceHost(*iface, ir.FamilyV4)
		}
	}
	target := to.String()
	port := 0
	if !r.DstPorts.Any && len(r.DstPorts.Ranges) == 1 && r.DstPorts.Ranges[0].Lo == r.DstPorts.Ranges[0].Hi {
		port = int(r.DstPorts.Ranges[0].Lo)
	} else if r.DNAT != nil {
		port = r.DNAT.Port
	}
	if port != 0 {
		target = fmt.Sprintf("%s:%d", target, port)
	}
	_ = d
	return strings.Join(parts, " ") + " dnat to " + target
}

func snatStmt(p *ir.Policy, r ir.Rule) string {
	var parts []string
	parts = append(parts, ifaceMatch(p, r.Src, "forward", true)...)
	parts = append(parts, ifaceMatch(p, r.Dst, "forward", false)...)
	parts = append(parts, addrMatch(ir.FamilyV4, r.Src, true)...)
	prefix := strings.TrimSpace(strings.Join(parts, " "))
	if prefix != "" {
		prefix += " "
	}
	if r.SNAT != nil && r.SNAT.Masq {
		return prefix + "masquerade"
	}
	to := ""
	if r.SNAT != nil && r.SNAT.Addr.IsValid() {
		to = r.SNAT.Addr.String()
		if r.SNAT.Port != 0 {
			to = fmt.Sprintf("%s:%d", to, r.SNAT.Port)
		}
	}
	return prefix + "snat to " + to
}

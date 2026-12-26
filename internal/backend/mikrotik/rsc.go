package mikrotik

import (
	"fmt"
	"strings"

	"larryr/gfw/internal/backend"
	"larryr/gfw/internal/ir"
)

func emitRSC(p *ir.Policy) string {
	var b strings.Builder
	b.WriteString(backend.Header("routeros", p) + "\n")
	b.WriteString("# Idempotent import: /import file=gfw.rsc\n")
	b.WriteString("# gfw-owned objects carry comment=gfw:<id> and are replaced as a set.\n")
	b.WriteString("# /import is not fully atomic; export before import for rollback.\n\n")
	writeRemove(&b)
	writeSettings(&b, p)
	writeIfaces(&b, p)
	writeLists(&b, p)
	writeNAT(&b, p)
	writeFilter(&b, p)
	writeRoutes(&b, p)
	if len(p.Native.RouterOS) > 0 {
		b.WriteString("\n# native routeros passthrough\n")
		for _, ln := range p.Native.RouterOS {
			b.WriteString(ln)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func writeRemove(b *strings.Builder) {
	b.WriteString("# --- remove previous gfw-owned objects ---\n")
	cmds := []string{
		"/ip firewall filter remove [find comment~\"^gfw:\"]",
		"/ipv6 firewall filter remove [find comment~\"^gfw:\"]",
		"/ip firewall nat remove [find comment~\"^gfw:\"]",
		"/ipv6 firewall nat remove [find comment~\"^gfw:\"]",
		"/ip firewall address-list remove [find comment~\"^gfw:\"]",
		"/ipv6 firewall address-list remove [find comment~\"^gfw:\"]",
		"/ip route remove [find comment~\"^gfw:\"]",
		"/ipv6 route remove [find comment~\"^gfw:\"]",
		"/ip address remove [find comment~\"^gfw:\"]",
		"/ipv6 address remove [find comment~\"^gfw:\"]",
		"/interface vlan remove [find comment~\"^gfw:\"]",
	}
	for _, c := range cmds {
		b.WriteString(c + "\n")
	}
	b.WriteByte('\n')
}

func writeSettings(b *strings.Builder, p *ir.Policy) {
	b.WriteString("# --- forwarding ---\n")
	yn := "no"
	if p.Options.Forwarding {
		yn = "yes"
	}
	fmt.Fprintf(b, "/ip settings set ip-forward=%s\n", yn)
	fmt.Fprintf(b, "/ipv6 settings set forward=%s\n\n", yn)
}

func writeIfaces(b *strings.Builder, p *ir.Policy) {
	b.WriteString("# --- interfaces, VLANs, addresses ---\n")
	for _, iface := range p.Interfaces {
		dev := backend.ROSDev(iface)
		if iface.HasVLAN && iface.VLAN > 0 {
			fmt.Fprintf(b, "/interface vlan add name=%s vlan-id=%d interface=%s comment=\"gfw:iface-%s\"\n",
				iface.Name, iface.VLAN, iface.Device, iface.Name)
		}
		if iface.None {
			continue
		}
		for _, h := range iface.Hosts {
			cidr := backend.AddrCIDR(iface, h)
			if h.Is6() {
				fmt.Fprintf(b, "/ipv6 address add address=%s interface=%s advertise=no comment=\"gfw:addr-%s-%s\"\n",
					cidr, dev, iface.Name, h)
			} else {
				fmt.Fprintf(b, "/ip address add address=%s interface=%s comment=\"gfw:addr-%s-%s\"\n",
					cidr, dev, iface.Name, h)
			}
		}
	}
	b.WriteByte('\n')
}

func writeLists(b *strings.Builder, p *ir.Policy) {
	b.WriteString("# --- address lists from aliases ---\n")
	for _, name := range backend.SortedAliasNames(p) {
		v4, v6 := backend.SplitSet(p.Aliases[name])
		writeListFamily(b, name, v4, false)
		writeListFamily(b, name, v6, true)
	}
	writeRuleLists(b, p)
	b.WriteByte('\n')
}

func writeRuleLists(b *strings.Builder, p *ir.Policy) {
	for _, r := range p.Rules {
		emitGeneratedList(b, r, r.Src, true)
		emitGeneratedList(b, r, r.Dst, false)
		if r.Dir == ir.TwoWay {
			emitGeneratedList(b, r, r.Dst, true)
			emitGeneratedList(b, r, r.Src, false)
		}
	}
}

func emitGeneratedList(b *strings.Builder, r ir.Rule, e ir.MatchEnd, src bool) {
	if e.Any || e.Local || len(e.Ifaces) > 0 || e.Set.Empty() {
		return
	}
	n := len(e.Set.Hosts) + len(e.Set.Prefixes) + len(e.Set.Ranges)
	if n <= 1 {
		return
	}
	name := listName(r, src)
	v4, v6 := backend.SplitSet(e.Set)
	writeNamedList(b, name, v4, false, r.ID)
	writeNamedList(b, name, v6, true, r.ID)
}

func writeNamedList(b *strings.Builder, name string, s ir.Set, v6 bool, id string) {
	path := "/ip firewall address-list"
	if v6 {
		path = "/ipv6 firewall address-list"
	}
	add := func(addr string) {
		fmt.Fprintf(b, "%s add list=%s address=%s comment=\"gfw:%s-list\"\n", path, name, addr, id)
	}
	for _, h := range s.Hosts {
		add(h.String())
	}
	for _, pref := range s.Prefixes {
		add(pref.String())
	}
	for _, rng := range s.Ranges {
		add(rng.From.String() + "-" + rng.To.String())
	}
}

func writeListFamily(b *strings.Builder, name string, s ir.Set, v6 bool) {
	path := "/ip firewall address-list"
	if v6 {
		path = "/ipv6 firewall address-list"
	}
	add := func(addr string) {
		fmt.Fprintf(b, "%s add list=gfw_%s address=%s comment=\"gfw:alias-%s\"\n", path, name, addr, name)
	}
	for _, h := range s.Hosts {
		add(h.String())
	}
	for _, pref := range s.Prefixes {
		add(pref.String())
	}
	for _, r := range s.Ranges {
		add(r.From.String() + "-" + r.To.String())
	}
}

func writeRoutes(b *strings.Builder, p *ir.Policy) {
	b.WriteString("# --- routes ---\n")
	for _, rt := range p.Routes {
		path := "/ip route"
		if rt.Family == ir.FamilyV6 || (rt.Dst.IsValid() && rt.Dst.Addr().Is6()) {
			path = "/ipv6 route"
		}
		line := fmt.Sprintf("%s add dst-address=%s", path, rt.Dst)
		if rt.Via.IsValid() {
			line += " gateway=" + rt.Via.String()
		} else if rt.Dev != "" {
			dev := rt.Dev
			if iface := backend.FindIface(p, rt.Dev); iface != nil {
				dev = backend.ROSDev(*iface)
			}
			line += " gateway=" + dev
		}
		if rt.Metric > 0 {
			line += fmt.Sprintf(" distance=%d", rt.Metric)
		}
		line += fmt.Sprintf(" comment=\"gfw:%s\"\n", rt.ID)
		b.WriteString(line)
	}
}

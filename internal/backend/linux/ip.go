package linux

import (
	"fmt"
	"strings"

	"larryr/gfw/internal/backend"
	"larryr/gfw/internal/ir"
)

func emitIP(p *ir.Policy) string {
	var b strings.Builder
	b.WriteString(backend.Header("linux", p) + "\n")
	b.WriteString("# ip -batch gfw.ip   # links, VLAN, addresses, routes\n")
	for _, iface := range p.Interfaces {
		if iface.None && !iface.HasVLAN {
			continue
		}
		dev := backend.LinuxDev(iface)
		if iface.HasVLAN && iface.VLAN > 0 {
			fmt.Fprintf(&b, "link add link %s name %s type vlan id %d\n", iface.Device, dev, iface.VLAN)
		}
		fmt.Fprintf(&b, "link set %s up\n", dev)
		if iface.None {
			continue
		}
		for _, h := range iface.Hosts {
			cidr := backend.AddrCIDR(iface, h)
			if h.Is6() {
				fmt.Fprintf(&b, "-6 addr replace %s dev %s\n", cidr, dev)
			} else {
				fmt.Fprintf(&b, "addr replace %s dev %s\n", cidr, dev)
			}
		}
	}
	for _, rt := range p.Routes {
		dev := rt.Dev
		if iface := backend.FindIface(p, rt.Dev); iface != nil {
			dev = backend.LinuxDev(*iface)
		}
		cmd := "route replace " + rt.Dst.String()
		if rt.Family == ir.FamilyV6 || (rt.Dst.IsValid() && rt.Dst.Addr().Is6()) {
			cmd = "-6 route replace " + rt.Dst.String()
		}
		if rt.Via.IsValid() {
			cmd += " via " + rt.Via.String()
		}
		if dev != "" {
			cmd += " dev " + dev
		}
		if rt.Metric > 0 {
			cmd += fmt.Sprintf(" metric %d", rt.Metric)
		}
		b.WriteString(cmd + "\n")
	}
	return b.String()
}

func emitSysctl(p *ir.Policy) string {
	var b strings.Builder
	b.WriteString(backend.Header("linux", p) + "\n")
	b.WriteString("# sysctl -p gfw.sysctl\n")
	v := "0"
	if p.Options.Forwarding {
		v = "1"
	}
	fmt.Fprintf(&b, "net.ipv4.ip_forward=%s\n", v)
	fmt.Fprintf(&b, "net.ipv6.conf.all.forwarding=%s\n", v)
	return b.String()
}

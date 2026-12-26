package ir

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// DumpText returns a deterministic IR listing for goldens.
func DumpText(p *Policy) string {
	if p == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "options established=%v logging=%v forwarding=%v default_rules=%v\n",
		p.Options.Established, p.Options.Logging, p.Options.Forwarding, p.Options.DefaultRules)
	if p.Options.Mgmt != nil {
		fmt.Fprintf(&b, "mgmt proto=%s dport=%d local=%v\n", p.Options.Mgmt.Proto, p.Options.Mgmt.DPort, p.Options.Mgmt.DstLocal)
	}
	for _, iface := range p.Interfaces {
		fmt.Fprintf(&b, "iface %s dev=%s vlan=%d ignore=%v prefixes=", iface.Name, iface.Device, iface.VLAN, iface.Ignore)
		for i, pref := range iface.Prefixes {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(pref.String())
		}
		b.WriteByte('\n')
	}
	names := make([]string, 0, len(p.Aliases))
	for n := range p.Aliases {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintf(&b, "alias %s %s\n", n, formatSet(p.Aliases[n]))
	}
	for _, r := range p.Routes {
		fmt.Fprintf(&b, "route %s via=%s dev=%s metric=%d\n", r.Dst, r.Via, r.Dev, r.Metric)
	}
	for _, r := range p.Rules {
		fmt.Fprintf(&b, "rule %s %s %s fam=%s src=%s dst=%s proto=%s snat=%s dnat=%s\n",
			r.ID, r.Action, dirName(r.Dir), r.Family, formatEnd(r.Src), formatEnd(r.Dst),
			strings.Join(r.Proto, ","), formatNAT(r.SNAT), formatNAT(r.DNAT))
	}
	fmt.Fprintf(&b, "defaults v4=%s v6=%s\n", p.Defaults.V4, p.Defaults.V6)
	for _, ln := range p.Native.Linux {
		fmt.Fprintf(&b, "native linux %s\n", ln)
	}
	for _, ln := range p.Native.RouterOS {
		fmt.Fprintf(&b, "native routeros %s\n", ln)
	}
	return b.String()
}

func dirName(d Dir) string {
	if d == TwoWay {
		return "<>"
	}
	return ">"
}

func formatEnd(e MatchEnd) string {
	if e.Any {
		return "*"
	}
	if e.Local {
		return "local"
	}
	if len(e.Ifaces) > 0 {
		return strings.Join(e.Ifaces, ",")
	}
	return formatSet(e.Set)
}

func formatSet(s Set) string {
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
	sort.Strings(parts)
	if len(parts) == 0 {
		return "{}"
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func formatNAT(n *NAT) string {
	if n == nil {
		return "-"
	}
	if n.Masq {
		return "masq"
	}
	if n.Port != 0 {
		return fmt.Sprintf("%s:%d", n.Addr, n.Port)
	}
	return n.Addr.String()
}

// DumpJSON returns deterministic JSON.
func DumpJSON(p *Policy) ([]byte, error) {
	type alias Policy
	return json.MarshalIndent(p, "", "  ")
}

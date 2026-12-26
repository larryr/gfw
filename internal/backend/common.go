package backend

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/netip"
	"path/filepath"
	"sort"
	"strings"

	"larryr/gfw/internal/ir"
)

// CompilerVersion is stamped into target artifact headers (R-TGT-14).
const CompilerVersion = "0.3.0-dev"

// PolicyHash is a stable digest of the IR dump so headers change with policy.
func PolicyHash(p *ir.Policy) string {
	sum := sha256.Sum256([]byte(ir.DumpText(p)))
	return hex.EncodeToString(sum[:8])
}

// Header is the first comment line of every artifact.
func Header(target string, p *ir.Policy) string {
	hash := ""
	if p != nil {
		hash = PolicyHash(p)
	}
	return fmt.Sprintf("# gfw %s target=%s sha256=%s", CompilerVersion, target, hash)
}

// LinuxDev is the kernel ifname: device, or device.vlan for tagged ifaces.
func LinuxDev(iface ir.Iface) string {
	if iface.HasVLAN && iface.VLAN > 0 {
		return fmt.Sprintf("%s.%d", iface.Device, iface.VLAN)
	}
	if iface.Device != "" {
		return iface.Device
	}
	return iface.Name
}

// ROSDev is the RouterOS interface name used in firewall matches.
// VLAN subifs are created under the policy name so rules stay readable.
func ROSDev(iface ir.Iface) string {
	if iface.HasVLAN && iface.VLAN > 0 {
		return iface.Name
	}
	if iface.Device != "" {
		return iface.Device
	}
	return iface.Name
}

// FindIface returns the named policy interface.
func FindIface(p *ir.Policy, name string) *ir.Iface {
	if p == nil {
		return nil
	}
	for i := range p.Interfaces {
		if p.Interfaces[i].Name == name {
			return &p.Interfaces[i]
		}
	}
	return nil
}

// IfaceHost returns the first host address of family fam on iface.
func IfaceHost(iface ir.Iface, fam ir.Family) netip.Addr {
	for _, h := range iface.Hosts {
		if fam == ir.FamilyUnspec || ir.FamilyOf(h) == fam {
			return h
		}
	}
	for _, pref := range iface.Prefixes {
		if fam == ir.FamilyUnspec || ir.FamilyOfPrefix(pref) == fam {
			return pref.Addr()
		}
	}
	return netip.Addr{}
}

// LocalHosts lists addresses of non-ignore interfaces.
func LocalHosts(p *ir.Policy, fam ir.Family) []netip.Addr {
	var out []netip.Addr
	seen := map[netip.Addr]bool{}
	for _, iface := range p.Interfaces {
		if iface.Ignore {
			continue
		}
		for _, h := range iface.Hosts {
			if fam != ir.FamilyUnspec && ir.FamilyOf(h) != fam {
				continue
			}
			if !seen[h] {
				seen[h] = true
				out = append(out, h)
			}
		}
	}
	return out
}

// RulePaths classifies an IR rule onto input/output/forward hooks.
func RulePaths(r ir.Rule) []string {
	srcLocal := r.Src.Local
	dstLocal := r.Dst.Local
	if dstLocal && srcLocal {
		return []string{"input", "output"}
	}
	if dstLocal {
		return []string{"input"}
	}
	if srcLocal {
		return []string{"output"}
	}
	var paths []string
	if r.Dst.Any {
		paths = append(paths, "input")
	}
	if r.Src.Any {
		paths = append(paths, "output")
	}
	paths = append(paths, "forward")
	return paths
}

// Origin formats file:line attribution for generated comments.
func Origin(r ir.Rule) string {
	file := r.File
	if file == "" {
		file = "<policy>"
	} else {
		file = filepath.Base(file)
	}
	if r.Line > 0 {
		return fmt.Sprintf("%s:%d", file, r.Line)
	}
	return file
}

// RuleComment is a deterministic source-attribution comment.
func RuleComment(r ir.Rule) string {
	return fmt.Sprintf("%s %s %s %s", r.ID, Origin(r), r.Action, dirWord(r.Dir))
}

func dirWord(d ir.Dir) string {
	if d == ir.TwoWay {
		return "<>"
	}
	return ">"
}

// SortedAliasNames returns alias names in deterministic order.
func SortedAliasNames(p *ir.Policy) []string {
	names := make([]string, 0, len(p.Aliases))
	for n := range p.Aliases {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// SplitSet partitions a set by family.
func SplitSet(s ir.Set) (v4, v6 ir.Set) {
	for _, h := range s.Hosts {
		if h.Is4() {
			v4.Hosts = append(v4.Hosts, h)
		} else if h.Is6() {
			v6.Hosts = append(v6.Hosts, h)
		}
	}
	for _, p := range s.Prefixes {
		if p.Addr().Is4() {
			v4.Prefixes = append(v4.Prefixes, p)
		} else if p.Addr().Is6() {
			v6.Prefixes = append(v6.Prefixes, p)
		}
	}
	for _, r := range s.Ranges {
		if r.From.Is4() {
			v4.Ranges = append(v4.Ranges, r)
		} else if r.From.Is6() {
			v6.Ranges = append(v6.Ranges, r)
		}
	}
	return
}

// AddrCIDR formats an interface host with its prefix length.
func AddrCIDR(iface ir.Iface, host netip.Addr) string {
	bits := 32
	if host.Is6() {
		bits = 128
	}
	for _, pref := range iface.Prefixes {
		if ir.FamilyOfPrefix(pref) == ir.FamilyOf(host) {
			bits = pref.Bits()
			break
		}
	}
	return fmt.Sprintf("%s/%d", host, bits)
}

// Quote quotes an nft/ROS identifier when needed.
func Quote(s string) string {
	if s == "" {
		return `""`
	}
	if strings.ContainsAny(s, " \t\"") {
		return fmt.Sprintf("%q", s)
	}
	return `"` + s + `"`
}

// IsIPv6NAT reports SNAT/DNAT/masquerade on an IPv6 rule.
func IsIPv6NAT(r ir.Rule) bool {
	if r.SNAT == nil && r.DNAT == nil {
		return false
	}
	if r.Family == ir.FamilyV6 {
		return true
	}
	if r.SNAT != nil && r.SNAT.Addr.IsValid() && r.SNAT.Addr.Is6() {
		return true
	}
	if r.DNAT != nil && r.DNAT.Addr.IsValid() && r.DNAT.Addr.Is6() {
		return true
	}
	return false
}

// FirstHost returns a translation address from a match end.
func FirstHost(e ir.MatchEnd) netip.Addr {
	if len(e.Set.Hosts) > 0 {
		return e.Set.Hosts[0]
	}
	if len(e.Set.Prefixes) > 0 {
		return e.Set.Prefixes[0].Addr()
	}
	return netip.Addr{}
}

// PortList renders a port set as a comma list (ROS) without braces.
func PortList(ps ir.PortSet) string {
	if ps.Any || len(ps.Ranges) == 0 {
		return ""
	}
	parts := make([]string, 0, len(ps.Ranges))
	for _, r := range ps.Ranges {
		if r.Lo == r.Hi {
			parts = append(parts, fmt.Sprintf("%d", r.Lo))
		} else {
			parts = append(parts, fmt.Sprintf("%d-%d", r.Lo, r.Hi))
		}
	}
	return strings.Join(parts, ",")
}

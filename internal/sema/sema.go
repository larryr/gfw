// Package sema resolves names, checks types, and builds IR.
package sema

import (
	"crypto/sha256"
	"encoding/hex"
	"net/netip"
	"strings"

	"larryr/gfw/internal/diag"
	"larryr/gfw/internal/ir"
	"larryr/gfw/internal/syntax"
)

// Result is the semantic analysis output.
type Result struct {
	Policy *ir.Policy
	Diags  diag.List
}

// Analyze builds IR from a parsed file.
func Analyze(f *syntax.File) Result {
	a := &analyzer{
		file:   f,
		policy: &ir.Policy{Aliases: map[string]ir.Set{}},
		names:  map[string]string{},
	}
	a.policy.Options = ir.Options{Established: true, Forwarding: true, DefaultRules: true}
	a.policy.Defaults = ir.Defaults{V4: ir.DefaultDrop, V6: ir.DefaultDrop}
	a.options()
	a.interfaces()
	a.aliases()
	a.routes()
	a.firewall()
	a.defaults()
	a.native()
	a.qos()
	a.mgmt()
	sum := sha256.Sum256([]byte(syntaxDump(f)))
	a.policy.SourceHash = hex.EncodeToString(sum[:8])
	return Result{Policy: a.policy, Diags: a.diags}
}

type analyzer struct {
	file     *syntax.File
	policy   *ir.Policy
	diags    diag.List
	names    map[string]string // name -> kind
	aliasAST map[string]syntax.AliasRHS
}

func (a *analyzer) err(code string, pos syntax.Pos, format string, args ...any) {
	a.diags = append(a.diags, diag.Errorf(code, pos.Span(), format, args...))
}

func (a *analyzer) warn(code string, pos syntax.Pos, format string, args ...any) {
	a.diags = append(a.diags, diag.Warnf(code, pos.Span(), format, args...))
}

func (a *analyzer) options() {
	if a.file.Options == nil {
		return
	}
	for _, st := range a.file.Options.Stmts {
		switch st.Key {
		case "established":
			a.policy.Options.Established = yes(st.Value)
		case "logging":
			a.policy.Options.Logging = yes(st.Value)
		case "forwarding":
			a.policy.Options.Forwarding = yes(st.Value)
		case "default_rules":
			a.policy.Options.DefaultRules = yes(st.Value)
		case "mgmt":
			// handled later
		default:
			a.err(diag.ESemOption, st.Pos, "unknown option %q", st.Key)
		}
	}
}

func yes(v string) bool {
	return v == "yes" || v == "true" || v == "1"
}

func (a *analyzer) interfaces() {
	if a.file.Ifaces == nil {
		return
	}
	for _, st := range a.file.Ifaces.Items {
		if _, ok := a.names[st.Name]; ok {
			a.err(diag.ESemDup, st.Pos, "duplicate name %q", st.Name)
		}
		a.names[st.Name] = "iface"
		if st.HasVLAN && (st.VLAN < 1 || st.VLAN > 4094) {
			a.err(diag.ESemVLAN, st.Pos, "VLAN id %d out of 1..4094", st.VLAN)
		}
		iface := ir.Iface{Name: st.Name, Device: st.Device, VLAN: st.VLAN, HasVLAN: st.HasVLAN, Ignore: st.Ignore, None: st.None}
		for _, addr := range st.Addrs {
			if host, err := netip.ParseAddr(addr.Text); err == nil {
				iface.Hosts = append(iface.Hosts, host)
			}
			// Interface addresses are host+prefixlen (iproute form: 10.0.10.1/24).
			// Host bits are the interface address, not a sloppy network prefix.
			pref, diags := parsePrefix(addr, false)
			a.diags = append(a.diags, diags...)
			if pref.IsValid() {
				iface.Prefixes = append(iface.Prefixes, pref.Masked())
			}
		}
		a.policy.Interfaces = append(a.policy.Interfaces, iface)
	}
}

func parsePrefix(lit syntax.AddrLit, allowHostBits bool) (netip.Prefix, diag.List) {
	var diags diag.List
	text := lit.Text
	if lit.Prefix >= 0 {
		text = lit.Text + "/" + itoa(lit.Prefix)
	} else if lit.Family == 4 {
		text = lit.Text + "/32"
	} else {
		text = lit.Text + "/128"
	}
	p, err := netip.ParsePrefix(text)
	if err != nil {
		// maybe host bits
		addr, aerr := netip.ParseAddr(lit.Text)
		if aerr != nil {
			diags = append(diags, diag.Errorf(diag.ESemAddr, lit.Pos.Span(), "invalid address %q", lit.Text))
			return netip.Prefix{}, diags
		}
		bits := lit.Prefix
		if bits < 0 {
			if addr.Is4() {
				bits = 32
			} else {
				bits = 128
			}
		}
		max := 32
		if addr.Is6() {
			max = 128
		}
		if bits < 0 || bits > max {
			diags = append(diags, diag.Errorf(diag.ESemCIDR, lit.Pos.Span(), "bad prefix length %d", bits))
			return netip.Prefix{}, diags
		}
		p = netip.PrefixFrom(addr, bits)
	}
	if lit.Prefix >= 0 {
		max := 32
		if p.Addr().Is6() {
			max = 128
		}
		if lit.Prefix > max {
			diags = append(diags, diag.Errorf(diag.ESemCIDR, lit.Pos.Span(), "bad prefix length %d", lit.Prefix))
			return netip.Prefix{}, diags
		}
	}
	masked := p.Masked()
	if allowHostBits && p.Addr() != masked.Addr() && lit.Prefix >= 0 {
		diags = append(diags, diag.Warnf(diag.WSemHostBits, lit.Pos.Span(),
			"host bits set in %s; using %s", p, masked))
		p = masked
	}
	return p, diags
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

func syntaxDump(f *syntax.File) string {
	if f == nil {
		return ""
	}
	return f.Path + ":" + itoa(len(f.FlattenRules()))
}

func splitFamily(s ir.Set) (v4, v6 ir.Set, mixed bool) {
	add := func(addr netip.Addr, pref *netip.Prefix, rng *ir.AddrRange) {
		fam := ir.FamilyOf(addr)
		dst := &v4
		if fam == ir.FamilyV6 {
			dst = &v6
		}
		if pref != nil {
			dst.Prefixes = append(dst.Prefixes, *pref)
		} else if rng != nil {
			dst.Ranges = append(dst.Ranges, *rng)
		} else {
			dst.Hosts = append(dst.Hosts, addr)
		}
	}
	for _, h := range s.Hosts {
		add(h, nil, nil)
	}
	for i := range s.Prefixes {
		add(s.Prefixes[i].Addr(), &s.Prefixes[i], nil)
	}
	for i := range s.Ranges {
		add(s.Ranges[i].From, nil, &s.Ranges[i])
	}
	mixed = !v4.Empty() && !v6.Empty()
	return
}

func protoFamilyConflict(protos []string, fam ir.Family) bool {
	for _, p := range protos {
		if p == "icmp" && fam == ir.FamilyV6 {
			return true
		}
		if p == "icmpv6" && fam == ir.FamilyV4 {
			return true
		}
	}
	return false
}

func listName(n string) bool {
	return strings.HasPrefix(n, "(") && strings.HasSuffix(n, ")")
}

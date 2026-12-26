package ir

import (
	"fmt"
	"net/netip"
	"strings"
)

// Packet is the explain/eval input.
type Packet struct {
	Family  Family
	IIF     string
	OIF     string
	Src     netip.Addr
	Dst     netip.Addr
	SPort   int
	DPort   int
	Proto   string
	CTState string // new, established, related, invalid
}

// Trace is the explain result (spec 03 §10).
type Trace struct {
	Verdict      string    `json:"verdict"`
	MatchedDeny  []string  `json:"matched_deny"`
	MatchedAllow []string  `json:"matched_allow"`
	DNAT         *NATHit   `json:"dnat"`
	SNAT         *NATHit   `json:"snat"`
	Route        *RouteHit `json:"route"`
	Path         string    `json:"path"`
	Steps        []Step    `json:"steps"`
}

type NATHit struct {
	Masquerade bool   `json:"masquerade,omitempty"`
	Addr       string `json:"addr,omitempty"`
	Port       int    `json:"port,omitempty"`
}

type RouteHit struct {
	Kind string `json:"kind"` // local, connected, route
	Dst  string `json:"dst,omitempty"`
	Via  string `json:"via,omitempty"`
	Dev  string `json:"dev,omitempty"`
}

type Step struct {
	Phase  string `json:"phase"`
	Detail string `json:"detail"`
}

// Eval runs the Mignis evaluation model against IR.
func Eval(p *Policy, pkt Packet) Trace {
	tr := Trace{MatchedDeny: []string{}, MatchedAllow: []string{}}
	if pkt.Family == FamilyUnspec {
		pkt.Family = FamilyOf(pkt.Src)
		if pkt.Family == FamilyUnspec {
			pkt.Family = FamilyOf(pkt.Dst)
		}
	}
	tr.Steps = append(tr.Steps, Step{Phase: "parse-packet", Detail: packetDetail(pkt)})
	if pkt.OIF == "" {
		if rh := routeFor(p, pkt, pathClass(p, pkt)); rh != nil && rh.Dev != "" {
			pkt.OIF = rh.Dev
		}
	}

	work := pkt
	if rule, hit := findDNAT(p, pkt); hit {
		// DNAT.Addr/Port are the original public match. Translate to the
		// internal destination host and port (CSF 2014 / spec 03).
		target := dnatTarget(rule)
		port := work.DPort
		if !rule.DstPorts.Any && len(rule.DstPorts.Ranges) == 1 && rule.DstPorts.Ranges[0].Lo == rule.DstPorts.Ranges[0].Hi {
			port = int(rule.DstPorts.Ranges[0].Lo)
		}
		tr.DNAT = &NATHit{Port: port}
		if target.IsValid() {
			tr.DNAT.Addr = target.String()
			work.Dst = target
		}
		work.DPort = port
		tr.Steps = append(tr.Steps, Step{Phase: "dnat", Detail: fmt.Sprintf("rule %s -> %s", rule.ID, work.Dst)})
	} else {
		tr.Steps = append(tr.Steps, Step{Phase: "dnat", Detail: "no DNAT"})
	}

	tr.Path = pathClass(p, work)

	var denyDrop, denyReject []string
	for _, r := range p.Rules {
		if r.Action != Drop && r.Action != Reject {
			continue
		}
		if matchRule(p, r, work) {
			tr.MatchedDeny = append(tr.MatchedDeny, r.ID)
			if r.Action == Reject {
				denyReject = append(denyReject, r.ID)
			} else {
				denyDrop = append(denyDrop, r.ID)
			}
		}
	}
	if len(tr.MatchedDeny) > 0 {
		if len(denyReject) > 0 {
			tr.Verdict = "reject"
			tr.Steps = append(tr.Steps, Step{Phase: "deny", Detail: "reject " + strings.Join(denyReject, ",")})
		} else {
			tr.Verdict = "drop"
			tr.Steps = append(tr.Steps, Step{Phase: "deny", Detail: "drop " + strings.Join(denyDrop, ",")})
		}
		return tr
	}
	tr.Steps = append(tr.Steps, Step{Phase: "deny", Detail: "no matching deny"})

	var snat *NAT
	for _, r := range p.Rules {
		if r.Action != Allow {
			continue
		}
		if matchRule(p, r, work) || (r.Dir == TwoWay && matchRuleReverse(p, r, work)) {
			tr.MatchedAllow = append(tr.MatchedAllow, r.ID)
			if r.SNAT != nil && snat == nil {
				snat = r.SNAT
			}
		}
	}
	if len(tr.MatchedAllow) > 0 {
		tr.Verdict = "accept"
		tr.Steps = append(tr.Steps, Step{Phase: "allow", Detail: strings.Join(tr.MatchedAllow, ",")})
		tr.Route = routeFor(p, work, tr.Path)
		tr.Steps = append(tr.Steps, Step{Phase: "route", Detail: routeDetail(tr.Route)})
		if snat != nil {
			tr.SNAT = natHit(snat)
			tr.Steps = append(tr.Steps, Step{Phase: "snat", Detail: formatNAT(snat)})
		} else {
			tr.Steps = append(tr.Steps, Step{Phase: "snat", Detail: "none"})
		}
		return tr
	}
	tr.Steps = append(tr.Steps, Step{Phase: "allow", Detail: "no matching allow"})

	st := strings.ToLower(pkt.CTState)
	if p.Options.Established && (st == "established" || st == "related") {
		tr.Verdict = "accept"
		tr.Steps = append(tr.Steps, Step{Phase: "established", Detail: st})
		tr.Route = routeFor(p, work, tr.Path)
		return tr
	}
	tr.Steps = append(tr.Steps, Step{Phase: "established", Detail: "not applied"})

	def := p.Defaults.V4
	if pkt.Family == FamilyV6 {
		def = p.Defaults.V6
	}
	if def == DefaultReject {
		tr.Verdict = "reject"
	} else {
		tr.Verdict = "drop"
	}
	tr.Steps = append(tr.Steps, Step{Phase: "defaults", Detail: tr.Verdict})
	tr.Route = routeFor(p, work, tr.Path)
	tr.Steps = append(tr.Steps, Step{Phase: "route", Detail: routeDetail(tr.Route)})
	tr.Steps = append(tr.Steps, Step{Phase: "snat", Detail: "none"})
	return tr
}

func packetDetail(pkt Packet) string {
	return fmt.Sprintf("%s %s %s:%d -> %s:%d iif=%s oif=%s ct=%s",
		pkt.Family, pkt.Proto, pkt.Src, pkt.SPort, pkt.Dst, pkt.DPort, pkt.IIF, pkt.OIF, pkt.CTState)
}

func dnatTarget(r Rule) netip.Addr {
	if len(r.Dst.Set.Hosts) > 0 {
		return r.Dst.Set.Hosts[0]
	}
	if len(r.Dst.Set.Prefixes) > 0 {
		return r.Dst.Set.Prefixes[0].Addr()
	}
	return netip.Addr{}
}

func findDNAT(p *Policy, pkt Packet) (Rule, bool) {
	for _, r := range p.Rules {
		if r.DNAT == nil {
			continue
		}
		if matchDNAT(p, r, pkt) {
			return r, true
		}
	}
	return Rule{}, false
}

// matchDNAT matches the original (pre-translation) packet.
func matchDNAT(p *Policy, r Rule, pkt Packet) bool {
	if r.Family != FamilyUnspec && pkt.Family != FamilyUnspec && r.Family != pkt.Family {
		return false
	}
	if !matchEnd(p, r.Src, pkt.Src, pkt.IIF, pkt, true) {
		return false
	}
	if r.DNAT.Addr.IsValid() && pkt.Dst != r.DNAT.Addr {
		return false
	}
	if r.DNAT.Port != 0 && pkt.DPort != r.DNAT.Port {
		return false
	}
	if r.DNAT.Port == 0 && !r.DstPorts.Contains(pkt.DPort) {
		return false
	}
	if !r.SrcPorts.Contains(pkt.SPort) {
		return false
	}
	return protoMatch(r.Proto, pkt.Proto)
}

func matchRule(p *Policy, r Rule, pkt Packet) bool {
	if r.Family != FamilyUnspec && pkt.Family != FamilyUnspec && r.Family != pkt.Family {
		return false
	}
	if !matchEnd(p, r.Src, pkt.Src, pkt.IIF, pkt, true) {
		return false
	}
	if !matchEnd(p, r.Dst, pkt.Dst, pkt.OIF, pkt, false) {
		return false
	}
	if !r.SrcPorts.Contains(pkt.SPort) {
		return false
	}
	if !r.DstPorts.Contains(pkt.DPort) {
		return false
	}
	if !protoMatch(r.Proto, pkt.Proto) {
		return false
	}
	return true
}

func matchRuleReverse(p *Policy, r Rule, pkt Packet) bool {
	if r.Family != FamilyUnspec && pkt.Family != FamilyUnspec && r.Family != pkt.Family {
		return false
	}
	if !matchEnd(p, r.Dst, pkt.Src, pkt.IIF, pkt, true) {
		return false
	}
	if !matchEnd(p, r.Src, pkt.Dst, pkt.OIF, pkt, false) {
		return false
	}
	if !r.DstPorts.Contains(pkt.SPort) {
		return false
	}
	if !r.SrcPorts.Contains(pkt.DPort) {
		return false
	}
	return protoMatch(r.Proto, pkt.Proto)
}

func matchEnd(p *Policy, e MatchEnd, addr netip.Addr, ifname string, pkt Packet, src bool) bool {
	if e.Any {
		return true
	}
	if e.Local {
		return isLocal(p, addr)
	}
	if len(e.Ifaces) > 0 {
		for _, name := range e.Ifaces {
			if ifname != "" && ifname == name {
				return true
			}
			if iface := findIface(p, name); iface != nil {
				for _, pref := range iface.Prefixes {
					if pref.Contains(addr) {
						return true
					}
				}
				// Destination zone: forwarded traffic whose route egresses this iface.
				if !src && addr.IsValid() && !isLocal(p, addr) && !onAnyConnected(p, addr) {
					rh := routeFor(p, pkt, "forward")
					if rh != nil && (rh.Dev == name || rh.Dev == iface.Device) {
						return true
					}
				}
			}
		}
		if e.Set.Empty() {
			return false
		}
	}
	if !e.Set.Empty() {
		return e.Set.Contains(addr)
	}
	return false
}

func isLocal(p *Policy, addr netip.Addr) bool {
	if !addr.IsValid() {
		return false
	}
	for _, iface := range p.Interfaces {
		if iface.Ignore {
			continue
		}
		for _, h := range iface.Hosts {
			if h == addr {
				return true
			}
		}
		for _, pref := range iface.Prefixes {
			if pref.Addr() == addr {
				return true
			}
		}
	}
	return false
}

func onAnyConnected(p *Policy, addr netip.Addr) bool {
	for _, iface := range p.Interfaces {
		for _, pref := range iface.Prefixes {
			if pref.Contains(addr) {
				return true
			}
		}
	}
	return false
}

func findIface(p *Policy, name string) *Iface {
	for i := range p.Interfaces {
		if p.Interfaces[i].Name == name {
			return &p.Interfaces[i]
		}
	}
	return nil
}

func protoMatch(rule []string, pkt string) bool {
	if len(rule) == 0 || pkt == "" {
		return true
	}
	pkt = strings.ToLower(pkt)
	if pkt == "ipv6-icmp" {
		pkt = "icmpv6"
	}
	for _, r := range rule {
		if r == pkt {
			return true
		}
	}
	return false
}

func pathClass(p *Policy, pkt Packet) string {
	if isLocal(p, pkt.Dst) {
		return "input"
	}
	if isLocal(p, pkt.Src) {
		return "output"
	}
	return "forward"
}

func routeFor(p *Policy, pkt Packet, path string) *RouteHit {
	if path == "input" {
		return &RouteHit{Kind: "local"}
	}
	for _, iface := range p.Interfaces {
		for _, pref := range iface.Prefixes {
			if pref.Contains(pkt.Dst) {
				return &RouteHit{Kind: "connected", Dst: pref.String(), Dev: iface.Name}
			}
		}
	}
	var best *Route
	bestBits := -1
	for i := range p.Routes {
		r := &p.Routes[i]
		if r.Family != FamilyUnspec && pkt.Family != FamilyUnspec && r.Family != pkt.Family {
			continue
		}
		if r.Dst.Contains(pkt.Dst) && r.Dst.Bits() > bestBits {
			best = r
			bestBits = r.Dst.Bits()
		}
	}
	if best != nil {
		h := &RouteHit{Kind: "route", Dst: best.Dst.String(), Dev: best.Dev}
		if best.Via.IsValid() {
			h.Via = best.Via.String()
		}
		return h
	}
	return &RouteHit{Kind: "none"}
}

func routeDetail(r *RouteHit) string {
	if r == nil {
		return "none"
	}
	return r.Kind + " " + r.Dst + " via " + r.Via + " dev " + r.Dev
}

func natHit(n *NAT) *NATHit {
	if n == nil {
		return nil
	}
	h := &NATHit{Masquerade: n.Masq, Port: n.Port}
	if n.Addr.IsValid() {
		h.Addr = n.Addr.String()
	}
	return h
}

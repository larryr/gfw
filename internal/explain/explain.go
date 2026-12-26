// Package explain traces a packet against IR. Same model for humans and agents.
package explain

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"strconv"
	"strings"

	"larryr/gfw/internal/diag"
	"larryr/gfw/internal/ir"
)

// Spec is a CLI/JSON packet description.
type Spec struct {
	Family  string `json:"family"`
	IIF     string `json:"iif"`
	OIF     string `json:"oif"`
	Src     string `json:"src"`
	Dst     string `json:"dst"`
	SPort   int    `json:"sport"`
	DPort   int    `json:"dport"`
	Proto   string `json:"proto"`
	CTState string `json:"ctstate"`
}

// Result is gfw.explain.v1 without the schema wrapper (CLI adds schema).
type Result struct {
	ir.Trace
}

// ParseSpec builds a packet from flags / JSON fields.
func ParseSpec(s Spec) (ir.Packet, diag.List) {
	var diags diag.List
	var pkt ir.Packet
	pkt.IIF = s.IIF
	pkt.OIF = s.OIF
	pkt.SPort = s.SPort
	pkt.DPort = s.DPort
	pkt.Proto = strings.ToLower(s.Proto)
	pkt.CTState = s.CTState
	if pkt.CTState == "" {
		pkt.CTState = "new"
	}
	switch strings.ToLower(s.Family) {
	case "inet", "ipv4", "ip", "v4":
		pkt.Family = ir.FamilyV4
	case "inet6", "ipv6", "v6":
		pkt.Family = ir.FamilyV6
	case "":
	default:
		diags = append(diags, diag.Errorf(diag.ESemFamily, diag.Span{Line: 1, Col: 1},
			"unknown family %q", s.Family))
	}
	if s.Src != "" {
		a, err := netip.ParseAddr(s.Src)
		if err != nil {
			diags = append(diags, diag.Errorf(diag.ESemAddr, diag.Span{Line: 1, Col: 1}, "bad --src"))
		} else {
			pkt.Src = a
			if pkt.Family == ir.FamilyUnspec {
				pkt.Family = ir.FamilyOf(a)
			}
		}
	}
	if s.Dst != "" {
		a, err := netip.ParseAddr(s.Dst)
		if err != nil {
			diags = append(diags, diag.Errorf(diag.ESemAddr, diag.Span{Line: 1, Col: 1}, "bad --dst"))
		} else {
			pkt.Dst = a
		}
	}
	return pkt, diags
}

// ParseTextSpec parses "family=inet src=... dst=..." or flag-like tokens.
func ParseTextSpec(s string) Spec {
	var spec Spec
	fields := strings.Fields(s)
	for _, f := range fields {
		k, v, ok := strings.Cut(f, "=")
		if !ok {
			continue
		}
		switch strings.TrimPrefix(k, "--") {
		case "family":
			spec.Family = v
		case "iif":
			spec.IIF = v
		case "oif":
			spec.OIF = v
		case "src":
			spec.Src = v
		case "dst":
			spec.Dst = v
		case "sport":
			spec.SPort, _ = strconv.Atoi(v)
		case "dport":
			spec.DPort, _ = strconv.Atoi(v)
		case "proto":
			spec.Proto = v
		case "ctstate":
			spec.CTState = v
		}
	}
	return spec
}

// Run evaluates the packet.
func Run(p *ir.Policy, pkt ir.Packet) ir.Trace {
	return ir.Eval(p, pkt)
}

// FormatText renders a human trace. Verdict and rule ids always appear.
func FormatText(tr ir.Trace) string {
	var b strings.Builder
	fmt.Fprintf(&b, "verdict: %s\n", tr.Verdict)
	fmt.Fprintf(&b, "path: %s\n", tr.Path)
	fmt.Fprintf(&b, "matched_deny: %s\n", strings.Join(tr.MatchedDeny, ","))
	fmt.Fprintf(&b, "matched_allow: %s\n", strings.Join(tr.MatchedAllow, ","))
	if tr.DNAT != nil {
		fmt.Fprintf(&b, "dnat: %s\n", natText(tr.DNAT))
	} else {
		b.WriteString("dnat: null\n")
	}
	if tr.SNAT != nil {
		fmt.Fprintf(&b, "snat: %s\n", natText(tr.SNAT))
	} else {
		b.WriteString("snat: null\n")
	}
	if tr.Route != nil {
		fmt.Fprintf(&b, "route: %s %s via %s dev %s\n", tr.Route.Kind, tr.Route.Dst, tr.Route.Via, tr.Route.Dev)
	}
	for _, st := range tr.Steps {
		fmt.Fprintf(&b, "step %s: %s\n", st.Phase, st.Detail)
	}
	return b.String()
}

func natText(n *ir.NATHit) string {
	if n.Masquerade {
		return "masquerade"
	}
	if n.Port != 0 {
		return fmt.Sprintf("%s:%d", n.Addr, n.Port)
	}
	return n.Addr
}

// JSON encodes the trace.
func JSON(tr ir.Trace) ([]byte, error) {
	return json.MarshalIndent(tr, "", "  ")
}

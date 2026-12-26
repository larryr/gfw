// Package mikrotik lowers IR to RouterOS v7 .rsc scripts.
package mikrotik

import (
	"larryr/gfw/internal/backend"
	"larryr/gfw/internal/diag"
	"larryr/gfw/internal/ir"
)

// Target implements backend.Target for MikroTik RouterOS v7.
type Target struct{}

func (Target) Name() string { return "routeros" }

// Lower emits a single gfw.rsc artifact.
func (Target) Lower(p *ir.Policy) ([]backend.Artifact, diag.List) {
	if p == nil {
		return nil, diag.List{diag.Errorf(diag.ETgtBackend, diag.Span{Line: 1, Col: 1}, "nil policy")}
	}
	diags := checkCaps(p)
	if diags.HasErrors() {
		return nil, diags
	}
	rsc := emitRSC(p)
	if extra := CheckRSC(rsc); extra.HasErrors() {
		diags = append(diags, extra...)
		return nil, diags
	}
	return []backend.Artifact{{Name: "gfw.rsc", Content: []byte(rsc)}}, diags
}

func checkCaps(p *ir.Policy) diag.List {
	var diags diag.List
	for _, r := range p.Rules {
		if backend.IsIPv6NAT(r) && !backend.ROSIPv6NAT() {
			diags = append(diags, diag.Errorf(diag.ETgtUnsup, diag.Span{File: r.File, Line: r.Line, Col: r.Col},
				"IPv6 NAT/NPTv6/masquerade is not supported on routeros v7 (feature matrix: no)").
				WithHint("restrict the NAT rule to IPv4; NPTv6 waits for CHR proof"))
		}
	}
	return diags
}

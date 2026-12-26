package mikrotik

import (
	"strings"

	"larryr/gfw/internal/diag"
)

// CheckRSC is the in-tree structural checker (R-TGT-16).
func CheckRSC(src string) diag.List {
	var diags diag.List
	if !strings.Contains(src, "# gfw ") {
		diags = append(diags, diag.Errorf(diag.ETgtBackend, diag.Span{Line: 1, Col: 1},
			"rsc missing gfw header"))
	}
	if !strings.Contains(src, "comment~\"^gfw:\"") && !strings.Contains(src, "comment~\"^gfw:\"") {
		// keep going
	}
	if !strings.Contains(src, `comment~"^gfw:"`) {
		diags = append(diags, diag.Errorf(diag.ETgtBackend, diag.Span{Line: 1, Col: 1},
			"rsc missing gfw: removal pass"))
	}
	if !strings.Contains(src, `comment="gfw:`) {
		diags = append(diags, diag.Errorf(diag.ETgtBackend, diag.Span{Line: 1, Col: 1},
			"rsc missing comment=gfw: tags"))
	}
	opens := strings.Count(src, "{")
	closes := strings.Count(src, "}")
	if opens != closes {
		diags = append(diags, diag.Errorf(diag.ETgtBackend, diag.Span{Line: 1, Col: 1},
			"rsc unbalanced braces"))
	}
	return diags
}

// DualStack reports whether an rsc mentions both /ip and /ipv6 firewall paths.
func DualStack(src string) bool {
	return strings.Contains(src, "/ip firewall filter") && strings.Contains(src, "/ipv6 firewall filter")
}

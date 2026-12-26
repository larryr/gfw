package check

import (
	"testing"

	"larryr/gfw/internal/sema"
	"larryr/gfw/internal/syntax"
)

func run(t *testing.T, src string) (diags []string) {
	t.Helper()
	f, pd := syntax.ParseSource("t.gfw", src, ".")
	if pd.HasErrors() {
		t.Fatalf("parse %v", pd)
	}
	r := sema.Analyze(f)
	if r.Diags.HasErrors() {
		t.Fatalf("sema %v", r.Diags)
	}
	for _, d := range append(r.Diags, Run(r.Policy)...) {
		diags = append(diags, d.Code)
	}
	return
}

func has(codes []string, c string) bool {
	for _, x := range codes {
		if x == c {
			return true
		}
	}
	return false
}

func TestIfOverlap(t *testing.T) {
	f, _ := syntax.ParseSource("t.gfw", "interfaces {\n lan eth0 10.0.1.0/24\n vpn eth1 10.0.1.0/24\n}\nfirewall { lan > * }\n", ".")
	r := sema.Analyze(f)
	d := Run(r.Policy)
	if !d.HasErrors() {
		t.Fatalf("expected if overlap, %v", d)
	}
}

func TestShadowOverlap(t *testing.T) {
	codes := run(t, `
interfaces { lan eth0 10.0.0.0/24
ext eth1 203.0.113.2/24 }
firewall {
  lan > ext:80-90 udp
  lan > *
}
`)
	if !has(codes, "W-SEM-SHADOW") && !has(codes, "W-SEM-OVERLAP") {
		t.Fatalf("expected shadow/overlap, %v", codes)
	}
}

func TestLockout(t *testing.T) {
	f, pd := syntax.ParseSource("t.gfw", `
options { mgmt 192.0.2.10 -> local:22 tcp }
interfaces { mgmt eth0 192.0.2.1/24 }
firewall { * / local:22 tcp }
`, ".")
	if pd.HasErrors() {
		t.Fatal(pd)
	}
	r := sema.Analyze(f)
	d := Run(r.Policy)
	found := false
	for _, x := range d {
		if x.Code == "E-SEM-LOCKOUT" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected lockout, sema=%v check=%v", r.Diags, d)
	}
}

func TestLockoutAllowed(t *testing.T) {
	f, _ := syntax.ParseSource("t.gfw", `
options { mgmt 10.0.0.0/24 -> local:22 tcp }
interfaces { lan eth0 10.0.0.1/24 }
firewall { * > local:22 tcp }
`, ".")
	r := sema.Analyze(f)
	d := Run(r.Policy)
	for _, x := range d {
		if x.Code == "E-SEM-LOCKOUT" {
			t.Fatalf("unexpected lockout: %v", d)
		}
	}
}

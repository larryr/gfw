package sema

import (
	"testing"

	"larryr/gfw/internal/syntax"
)

func analyze(t *testing.T, src string) Result {
	t.Helper()
	f, diags := syntax.ParseSource("t.gfw", src, ".")
	if diags.HasErrors() {
		t.Fatalf("parse: %v", diags)
	}
	return Analyze(f)
}

func TestUnknownName(t *testing.T) {
	r := analyze(t, "interfaces { lan eth0 10.0.0.1/24 }\nfirewall { lan > wlan }\n")
	if !r.Diags.HasErrors() {
		t.Fatal("expected E-SEM-NAME")
	}
}

func TestFamilyMismatch(t *testing.T) {
	r := analyze(t, "interfaces { lan eth0 10.0.0.1/24 }\nfirewall { 10.0.0.2 > 2001:db8::1 }\n")
	found := false
	for _, d := range r.Diags {
		if d.Code == "E-SEM-FAMILY" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected family error, got %v", r.Diags)
	}
}

func TestHostBitsWarn(t *testing.T) {
	r := analyze(t, "interfaces { lan eth0 10.0.0.1/24 }\naliases { bad 10.0.0.1/24 }\nfirewall { lan > * }\n")
	found := false
	for _, d := range r.Diags {
		if d.Code == "W-SEM-HOSTBITS" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected host bits warning, got %v", r.Diags)
	}
}

func TestInterfaceHostBitsAreAddress(t *testing.T) {
	r := analyze(t, "interfaces { lan eth0 10.0.0.1/24 }\nfirewall { lan > * }\n")
	for _, d := range r.Diags {
		if d.Code == "W-SEM-HOSTBITS" {
			t.Fatalf("interface address must not warn host bits: %v", r.Diags)
		}
	}
	if len(r.Policy.Interfaces) != 1 || len(r.Policy.Interfaces[0].Hosts) != 1 {
		t.Fatalf("expected interface host, got %+v", r.Policy.Interfaces)
	}
	if r.Policy.Interfaces[0].Hosts[0].String() != "10.0.0.1" {
		t.Fatalf("host %s", r.Policy.Interfaces[0].Hosts[0])
	}
}

func TestAliasCycle(t *testing.T) {
	r := analyze(t, "aliases { a b\nb a }\ninterfaces { lan eth0 10.0.0.1/24 }\nfirewall { a > lan }\n")
	found := false
	for _, d := range r.Diags {
		if d.Code == "E-SEM-CYCLE" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected cycle, got %v", r.Diags)
	}
}

func TestPortRange(t *testing.T) {
	r := analyze(t, "interfaces { lan eth0 10.0.0.1/24 }\nfirewall { lan > *:90-80 tcp }\n")
	if !r.Diags.HasErrors() {
		t.Fatal("expected port range error")
	}
}

func TestDualStackSplit(t *testing.T) {
	src := `
interfaces {
  wan eth0 203.0.113.2/24 2001:db8:1::2/64
  lan eth1 10.0.10.1/24 2001:db8:10::1/64
}
firewall { lan > wan }
`
	r := analyze(t, src)
	if r.Diags.HasErrors() {
		t.Fatalf("%v", r.Diags)
	}
	if len(r.Policy.Rules) < 2 {
		t.Fatalf("expected v4 and v6 rules, got %d", len(r.Policy.Rules))
	}
}

func TestSectionOrderIR(t *testing.T) {
	a := analyze(t, "firewall { lan > * }\ninterfaces { lan eth0 10.0.0.1/24 }\n")
	b := analyze(t, "interfaces { lan eth0 10.0.0.1/24 }\nfirewall { lan > * }\n")
	if a.Diags.HasErrors() || b.Diags.HasErrors() {
		t.Fatalf("%v %v", a.Diags, b.Diags)
	}
	if len(a.Policy.Rules) != len(b.Policy.Rules) {
		t.Fatal("section order changed rule count")
	}
}

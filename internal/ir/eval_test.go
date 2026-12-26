package ir

import (
	"net/netip"
	"testing"
)

func TestSetContains(t *testing.T) {
	s := Set{Hosts: []netip.Addr{netip.MustParseAddr("10.0.0.2")}}
	if !s.Contains(netip.MustParseAddr("10.0.0.2")) {
		t.Fatal("host")
	}
	p := Set{Prefixes: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/24")}}
	if !p.Contains(netip.MustParseAddr("10.0.0.9")) {
		t.Fatal("prefix")
	}
}

func TestDumpStable(t *testing.T) {
	p := &Policy{
		Options:  Options{Established: true, Forwarding: true, DefaultRules: true},
		Aliases:  map[string]Set{"b": {}, "a": {}},
		Defaults: Defaults{},
	}
	a := DumpText(p)
	b := DumpText(p)
	if a != b {
		t.Fatal("dump not stable")
	}
}

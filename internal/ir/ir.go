// Package ir is the target-independent intermediate representation.
// Backends and explain consume only this model.
package ir

import (
	"net/netip"
)

type Family int

const (
	FamilyUnspec Family = iota
	FamilyV4
	FamilyV6
)

func (f Family) String() string {
	switch f {
	case FamilyV4:
		return "ipv4"
	case FamilyV6:
		return "ipv6"
	}
	return "unspec"
}

type Action int

const (
	Allow Action = iota
	Drop
	Reject
)

func (a Action) String() string {
	switch a {
	case Drop:
		return "drop"
	case Reject:
		return "reject"
	}
	return "allow"
}

type Dir int

const (
	OneWay Dir = iota
	TwoWay
)

type DefaultAction int

const (
	DefaultDrop DefaultAction = iota
	DefaultReject
)

func (d DefaultAction) String() string {
	if d == DefaultReject {
		return "reject"
	}
	return "drop"
}

// Policy is the compiled, target-independent program.
type Policy struct {
	Options    Options
	Interfaces []Iface
	Aliases    map[string]Set
	Routes     []Route
	Rules      []Rule
	Defaults   Defaults
	Native     Native
	SourceHash string
}

type Options struct {
	Established  bool
	Logging      bool
	Forwarding   bool
	DefaultRules bool
	Mgmt         *Flow
}

type Flow struct {
	Src, Dst netip.Addr
	SrcPref  *netip.Prefix
	DstLocal bool
	SPort    int
	DPort    int
	Proto    string
	Family   Family
}

type Iface struct {
	Name     string
	Device   string
	VLAN     int
	HasVLAN  bool
	Prefixes []netip.Prefix
	Hosts    []netip.Addr // original interface addresses before masking
	Ignore   bool
	None     bool
}

type Route struct {
	Family Family
	Dst    netip.Prefix
	Via    netip.Addr
	Dev    string
	Metric int
	ID     string
}

type Defaults struct {
	V4 DefaultAction
	V6 DefaultAction
}

type Native struct {
	Linux    []string
	RouterOS []string
}

type Rule struct {
	ID       string
	File     string
	Line     int
	Col      int
	Action   Action
	Dir      Dir
	Src      MatchEnd
	Dst      MatchEnd
	SrcPorts PortSet
	DstPorts PortSet
	Proto    []string
	SNAT     *NAT
	DNAT     *NAT
	Family   Family
}

type MatchEnd struct {
	Any    bool
	Local  bool
	Ifaces []string
	Set    Set
}

type NAT struct {
	Masq bool
	Addr netip.Addr
	Port int
}

type PortRange struct {
	Lo, Hi uint16
}

type PortSet struct {
	Any    bool
	Ranges []PortRange
}

// Set is a flattened address/prefix/range collection for one family mix.
type Set struct {
	Prefixes []netip.Prefix
	Ranges   []AddrRange
	Hosts    []netip.Addr
}

type AddrRange struct {
	From, To netip.Addr
}

func (s Set) Empty() bool {
	return len(s.Prefixes) == 0 && len(s.Ranges) == 0 && len(s.Hosts) == 0
}

func FamilyOf(a netip.Addr) Family {
	if a.Is4() {
		return FamilyV4
	}
	if a.Is6() {
		return FamilyV6
	}
	return FamilyUnspec
}

func FamilyOfPrefix(p netip.Prefix) Family {
	return FamilyOf(p.Addr())
}

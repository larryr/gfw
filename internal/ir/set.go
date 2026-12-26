package ir

import (
	"net/netip"
)

// Contains reports whether addr is covered by the set.
func (s Set) Contains(addr netip.Addr) bool {
	if !addr.IsValid() {
		return false
	}
	for _, h := range s.Hosts {
		if h == addr {
			return true
		}
	}
	for _, p := range s.Prefixes {
		if p.Contains(addr) {
			return true
		}
	}
	for _, r := range s.Ranges {
		if addr.Compare(r.From) >= 0 && addr.Compare(r.To) <= 0 && FamilyOf(addr) == FamilyOf(r.From) {
			return true
		}
	}
	return false
}

// Overlaps is a conservative overlap test used by the checker.
func (s Set) Overlaps(o Set) bool {
	if s.Empty() || o.Empty() {
		return true // empty means "unspecified / any" at MatchEnd level
	}
	for _, h := range s.Hosts {
		if o.Contains(h) {
			return true
		}
	}
	for _, h := range o.Hosts {
		if s.Contains(h) {
			return true
		}
	}
	for _, p := range s.Prefixes {
		if o.Contains(p.Addr()) || o.Contains(lastAddr(p)) {
			return true
		}
		for _, q := range o.Prefixes {
			if p.Overlaps(q) {
				return true
			}
		}
	}
	for _, r := range s.Ranges {
		if o.Contains(r.From) || o.Contains(r.To) {
			return true
		}
	}
	return false
}

// Covers reports whether s contains every address in o (approximate).
func (s Set) Covers(o Set) bool {
	if o.Empty() {
		return s.Empty()
	}
	for _, h := range o.Hosts {
		if !s.Contains(h) {
			return false
		}
	}
	for _, p := range o.Prefixes {
		if !s.Contains(p.Addr()) || !s.Contains(lastAddr(p)) {
			return false
		}
	}
	for _, r := range o.Ranges {
		if !s.Contains(r.From) || !s.Contains(r.To) {
			return false
		}
	}
	return true
}

func lastAddr(p netip.Prefix) netip.Addr {
	a := p.Addr()
	if a.Is4() {
		b := a.As4()
		bits := p.Bits()
		for i := bits; i < 32; i++ {
			b[i/8] |= 1 << (7 - uint(i%8))
		}
		return netip.AddrFrom4(b)
	}
	b := a.As16()
	bits := p.Bits()
	for i := bits; i < 128; i++ {
		b[i/8] |= 1 << (7 - uint(i%8))
	}
	return netip.AddrFrom16(b)
}

func (p PortSet) Contains(port int) bool {
	if p.Any || len(p.Ranges) == 0 {
		return true
	}
	if port <= 0 {
		return p.Any
	}
	for _, r := range p.Ranges {
		if uint16(port) >= r.Lo && uint16(port) <= r.Hi {
			return true
		}
	}
	return false
}

func (p PortSet) Overlaps(o PortSet) bool {
	if p.Any || o.Any || len(p.Ranges) == 0 || len(o.Ranges) == 0 {
		return true
	}
	for _, a := range p.Ranges {
		for _, b := range o.Ranges {
			if a.Lo <= b.Hi && b.Lo <= a.Hi {
				return true
			}
		}
	}
	return false
}

func (p PortSet) Covers(o PortSet) bool {
	if p.Any || len(p.Ranges) == 0 {
		return true
	}
	if o.Any || len(o.Ranges) == 0 {
		return false
	}
	for _, b := range o.Ranges {
		covered := false
		for _, a := range p.Ranges {
			if a.Lo <= b.Lo && a.Hi >= b.Hi {
				covered = true
				break
			}
		}
		if !covered {
			return false
		}
	}
	return true
}

func ProtoOverlap(a, b []string) bool {
	if len(a) == 0 || len(b) == 0 {
		return true
	}
	for _, x := range a {
		for _, y := range b {
			if x == y {
				return true
			}
		}
	}
	return false
}

func ProtoCovers(broad, narrow []string) bool {
	if len(broad) == 0 {
		return true
	}
	if len(narrow) == 0 {
		return false
	}
	for _, n := range narrow {
		ok := false
		for _, b := range broad {
			if b == n {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

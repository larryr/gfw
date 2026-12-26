package vm

import (
	"fmt"
)

// Endpoint is a namespace peer on one L2 segment.
type Endpoint struct {
	NS     string
	Bridge string
	VethNS string
	VethBR string
	V4     string
	V6     string
	GW4    string
	GW6    string
	Routes []PeerRoute
}

// PeerRoute is an extra prefix via a gateway inside the endpoint namespace.
type PeerRoute struct {
	Prefix string
	Via    string
	IPv6   bool
}

// TapLink is a QEMU tap enslaved to a bridge.
type TapLink struct {
	Tap    string
	Bridge string
}

// Fabric is a set of bridges, taps, and namespace peers for one lab.
type Fabric struct {
	Bridges    []string
	Taps       []TapLink
	Endpoints  []Endpoint
	Namespaces []string
}

// Setup builds bridges, taps, and peers. Caller must Cleanup.
func (f *Fabric) Setup() error {
	f.Cleanup()
	seenNS := map[string]bool{}
	for _, ep := range f.Endpoints {
		if seenNS[ep.NS] {
			continue
		}
		seenNS[ep.NS] = true
		if _, err := Sudo("ip", "netns", "add", ep.NS); err != nil {
			return err
		}
		if _, err := Netns(ep.NS, "ip", "link", "set", "lo", "up"); err != nil {
			return err
		}
		_, _ = Netns(ep.NS, "sysctl", "-w", "net.ipv6.conf.all.disable_ipv6=0")
		f.Namespaces = append(f.Namespaces, ep.NS)
	}
	for _, br := range f.Bridges {
		if _, err := Sudo("ip", "link", "add", br, "type", "bridge"); err != nil {
			return err
		}
		_, _ = Sudo("ip", "link", "set", br, "up")
		_, _ = Sudo("sysctl", "-w", "net.ipv6.conf."+br+".disable_ipv6=0")
	}
	for _, tap := range f.Taps {
		if _, err := Sudo("ip", "tuntap", "add", tap.Tap, "mode", "tap"); err != nil {
			return err
		}
		if _, err := Sudo("ip", "link", "set", tap.Tap, "master", tap.Bridge); err != nil {
			return err
		}
		if _, err := Sudo("ip", "link", "set", tap.Tap, "up"); err != nil {
			return err
		}
	}
	_, _ = Sudo("sysctl", "-w", "net.bridge.bridge-nf-call-iptables=0")
	_, _ = Sudo("sysctl", "-w", "net.bridge.bridge-nf-call-ip6tables=0")
	for _, ep := range f.Endpoints {
		if err := attachEndpoint(ep); err != nil {
			return err
		}
	}
	return nil
}

func attachEndpoint(ep Endpoint) error {
	if _, err := Sudo("ip", "link", "add", ep.VethNS, "type", "veth", "peer", "name", ep.VethBR); err != nil {
		return err
	}
	if _, err := Sudo("ip", "link", "set", ep.VethBR, "master", ep.Bridge); err != nil {
		return err
	}
	if _, err := Sudo("ip", "link", "set", ep.VethBR, "up"); err != nil {
		return err
	}
	if _, err := Sudo("ip", "link", "set", ep.VethNS, "netns", ep.NS); err != nil {
		return err
	}
	if _, err := Netns(ep.NS, "ip", "link", "set", ep.VethNS, "name", "eth0"); err != nil {
		return err
	}
	if _, err := Netns(ep.NS, "ip", "link", "set", "eth0", "up"); err != nil {
		return err
	}
	if ep.V4 != "" {
		if _, err := Netns(ep.NS, "ip", "addr", "replace", ep.V4, "dev", "eth0"); err != nil {
			return err
		}
	}
	if ep.V6 != "" {
		if _, err := Netns(ep.NS, "ip", "-6", "addr", "replace", ep.V6, "dev", "eth0", "nodad"); err != nil {
			return err
		}
	}
	if ep.GW4 != "" {
		if _, err := Netns(ep.NS, "ip", "route", "replace", "default", "via", ep.GW4); err != nil {
			return err
		}
	}
	if ep.GW6 != "" {
		if _, err := Netns(ep.NS, "ip", "-6", "route", "replace", "default", "via", ep.GW6); err != nil {
			return err
		}
	}
	for _, rt := range ep.Routes {
		if rt.IPv6 {
			if _, err := Netns(ep.NS, "ip", "-6", "route", "replace", rt.Prefix, "via", rt.Via); err != nil {
				return err
			}
			continue
		}
		if _, err := Netns(ep.NS, "ip", "route", "replace", rt.Prefix, "via", rt.Via); err != nil {
			return err
		}
	}
	return nil
}

// Cleanup removes fabric links and namespaces.
func (f *Fabric) Cleanup() {
	if f == nil {
		return
	}
	for _, ep := range f.Endpoints {
		_, _ = Sudo("ip", "link", "del", ep.VethBR)
		_, _ = Sudo("ip", "link", "del", ep.VethNS)
	}
	for _, tap := range f.Taps {
		_, _ = Sudo("ip", "link", "del", tap.Tap)
	}
	for _, br := range f.Bridges {
		_, _ = Sudo("ip", "link", "del", br)
	}
	nss := f.Namespaces
	if len(nss) == 0 {
		seen := map[string]bool{}
		for _, ep := range f.Endpoints {
			if !seen[ep.NS] {
				nss = append(nss, ep.NS)
				seen[ep.NS] = true
			}
		}
	}
	for _, ns := range nss {
		_, _ = Sudo("ip", "netns", "del", ns)
	}
}

// MustCIDR is a tiny helper for tests and fabric builders.
func MustCIDR(addr string, bits int) string {
	return fmt.Sprintf("%s/%d", addr, bits)
}

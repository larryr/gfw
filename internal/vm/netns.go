package vm

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var labNS = []string{NSDUT, NSLAN, NSWAN, NSMGMT}

// CleanupLab removes namespaces, bridges, and taps from a previous run.
func CleanupLab() {
	_ = stopNamedQEMU()
	for _, ns := range labNS {
		_, _ = Sudo("ip", "netns", "del", ns)
	}
	for _, br := range []string{BrLAN, BrWAN, BrMGMT} {
		_, _ = Sudo("ip", "link", "del", br)
	}
	for _, tap := range []string{TapLAN, TapWAN, TapMGMT} {
		_, _ = Sudo("ip", "link", "del", tap)
	}
	for _, link := range []string{"gfw-lan0", "gfw-wan0", "gfw-mgmt0", "gfw-lan-br", "gfw-wan-br", "gfw-mgmt-br",
		"gfw-dut-lan", "gfw-dut-wan", "gfw-dut-mgmt"} {
		_, _ = Sudo("ip", "link", "del", link)
	}
}

// SetupNetnsDUT builds a Linux router namespace plus lan/wan/mgmt peers.
func SetupNetnsDUT() error {
	CleanupLab()
	for _, ns := range labNS {
		if _, err := Sudo("ip", "netns", "add", ns); err != nil {
			return err
		}
		if _, err := Netns(ns, "ip", "link", "set", "lo", "up"); err != nil {
			return err
		}
		_, _ = Netns(ns, "sysctl", "-w", "net.ipv6.conf.all.disable_ipv6=0")
	}
	pairs := []struct {
		dut, peer, ns, dutIf, peerIf string
	}{
		{"gfw-dut-wan", "gfw-wan0", NSWAN, LinuxWAN, "eth0"},
		{"gfw-dut-lan", "gfw-lan0", NSLAN, LinuxLAN, "eth0"},
		{"gfw-dut-mgmt", "gfw-mgmt0", NSMGMT, LinuxMGMT, "eth0"},
	}
	for _, p := range pairs {
		if _, err := Sudo("ip", "link", "add", p.dut, "type", "veth", "peer", "name", p.peer); err != nil {
			return err
		}
		if _, err := Sudo("ip", "link", "set", p.dut, "netns", NSDUT); err != nil {
			return err
		}
		if _, err := Sudo("ip", "link", "set", p.peer, "netns", p.ns); err != nil {
			return err
		}
		if _, err := Netns(NSDUT, "ip", "link", "set", p.dut, "name", p.dutIf); err != nil {
			return err
		}
		if _, err := Netns(p.ns, "ip", "link", "set", p.peer, "name", p.peerIf); err != nil {
			return err
		}
		if _, err := Netns(NSDUT, "ip", "link", "set", p.dutIf, "up"); err != nil {
			return err
		}
		if _, err := Netns(p.ns, "ip", "link", "set", p.peerIf, "up"); err != nil {
			return err
		}
	}
	return configurePeers()
}

// SetupQEMUPeers builds bridges, taps, and peer namespaces for a guest DUT.
func SetupQEMUPeers() error {
	CleanupLab()
	for _, ns := range []string{NSLAN, NSWAN, NSMGMT} {
		if _, err := Sudo("ip", "netns", "add", ns); err != nil {
			return err
		}
		if _, err := Netns(ns, "ip", "link", "set", "lo", "up"); err != nil {
			return err
		}
		_, _ = Netns(ns, "sysctl", "-w", "net.ipv6.conf.all.disable_ipv6=0")
	}
	type seg struct {
		br, tap, vethNS, vethBR, ns string
	}
	segs := []seg{
		{BrWAN, TapWAN, "gfw-wan0", "gfw-wan-br", NSWAN},
		{BrLAN, TapLAN, "gfw-lan0", "gfw-lan-br", NSLAN},
		{BrMGMT, TapMGMT, "gfw-mgmt0", "gfw-mgmt-br", NSMGMT},
	}
	for _, s := range segs {
		if _, err := Sudo("ip", "link", "add", s.br, "type", "bridge"); err != nil {
			return err
		}
		_, _ = Sudo("ip", "link", "set", s.br, "up")
		_, _ = Sudo("sysctl", "-w", "net.ipv6.conf."+s.br+".disable_ipv6=0")
		if _, err := Sudo("ip", "tuntap", "add", s.tap, "mode", "tap"); err != nil {
			return err
		}
		if _, err := Sudo("ip", "link", "set", s.tap, "master", s.br); err != nil {
			return err
		}
		if _, err := Sudo("ip", "link", "set", s.tap, "up"); err != nil {
			return err
		}
		if _, err := Sudo("ip", "link", "add", s.vethNS, "type", "veth", "peer", "name", s.vethBR); err != nil {
			return err
		}
		if _, err := Sudo("ip", "link", "set", s.vethBR, "master", s.br); err != nil {
			return err
		}
		if _, err := Sudo("ip", "link", "set", s.vethBR, "up"); err != nil {
			return err
		}
		if _, err := Sudo("ip", "link", "set", s.vethNS, "netns", s.ns); err != nil {
			return err
		}
		if _, err := Netns(s.ns, "ip", "link", "set", s.vethNS, "name", "eth0"); err != nil {
			return err
		}
		if _, err := Netns(s.ns, "ip", "link", "set", "eth0", "up"); err != nil {
			return err
		}
	}
	_, _ = Sudo("sysctl", "-w", "net.bridge.bridge-nf-call-iptables=0")
	_, _ = Sudo("sysctl", "-w", "net.bridge.bridge-nf-call-ip6tables=0")
	return configurePeers()
}

func configurePeers() error {
	// LAN client
	if err := peerAddr(NSLAN, LANClient4+"/24", LANClient6+"/64"); err != nil {
		return err
	}
	if _, err := Netns(NSLAN, "ip", "route", "replace", "default", "via", DUTLAN4); err != nil {
		return err
	}
	if _, err := Netns(NSLAN, "ip", "-6", "route", "replace", "default", "via", DUTLAN6); err != nil {
		return err
	}
	// WAN peer / default gateway
	if err := peerAddr(NSWAN, WANPeer4+"/24", WANPeer6+"/64"); err != nil {
		return err
	}
	_, _ = Netns(NSWAN, "ip", "route", "replace", LANPrefix4, "via", DUTWAN4)
	_, _ = Netns(NSWAN, "ip", "-6", "route", "replace", LANPrefix6, "via", DUTWAN6)
	// mgmt client
	if err := peerAddr(NSMGMT, MGMTClient+"/24", ""); err != nil {
		return err
	}
	if _, err := Netns(NSMGMT, "ip", "route", "replace", DUTMGMT4+"/32", "dev", "eth0"); err != nil {
		return err
	}
	return nil
}

func peerAddr(ns, v4, v6 string) error {
	if _, err := Netns(ns, "ip", "addr", "replace", v4, "dev", "eth0"); err != nil {
		return err
	}
	if v6 != "" {
		if _, err := Netns(ns, "ip", "-6", "addr", "replace", v6, "dev", "eth0", "nodad"); err != nil {
			return err
		}
	}
	return nil
}

// ApplyLinuxNetns copies artifacts into the DUT namespace and applies them.
func ApplyLinuxNetns(artDir string) error {
	if _, err := Netns(NSDUT, "sysctl", "-p", filepath.Join(artDir, "gfw.sysctl")); err != nil {
		return err
	}
	_, _ = Netns(NSDUT, "sysctl", "-w", "net.ipv6.conf.all.accept_dad=0")
	_, _ = Netns(NSDUT, "sysctl", "-w", "net.ipv6.conf.default.accept_dad=0")
	if err := ApplyIPFile(filepath.Join(artDir, "gfw.ip"), func(name string, args ...string) (string, error) {
		return Netns(NSDUT, name, args...)
	}); err != nil {
		return err
	}
	if _, err := Netns(NSDUT, "nft", "-f", filepath.Join(artDir, "gfw.nft")); err != nil {
		return err
	}
	return nil
}

// DumpLinuxNetns collects nft/ip state for artifacts.
func DumpLinuxNetns() map[string][]byte {
	out := map[string][]byte{}
	if s, err := Netns(NSDUT, "nft", "list", "ruleset"); err == nil {
		out["nft.ruleset"] = []byte(s)
	}
	if s, err := Netns(NSDUT, "ip", "addr"); err == nil {
		out["ip.addr"] = []byte(s)
	}
	if s, err := Netns(NSDUT, "ip", "route"); err == nil {
		out["ip.route"] = []byte(s)
	}
	return out
}

func stopNamedQEMU() error {
	// Best-effort: kill leftover qemu started by this harness via pid files in artifacts.
	return nil
}

// RequireTools fails if a lab prerequisite is missing.
func RequireTools(names ...string) error {
	var missing []string
	for _, n := range names {
		if _, err := LookPath(n); err != nil {
			missing = append(missing, n)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing tools: %s", strings.Join(missing, ", "))
	}
	return nil
}

// WriteTempKey generates an ed25519 keypair under dir.
func WriteTempKey(dir string) (priv, pub string, err error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", "", err
	}
	priv = filepath.Join(dir, "id_ed25519")
	_ = os.Remove(priv)
	_ = os.Remove(priv + ".pub")
	if _, err := Run("ssh-keygen", "-t", "ed25519", "-N", "", "-f", priv, "-C", "gfw-lab"); err != nil {
		return "", "", err
	}
	return priv, priv + ".pub", nil
}

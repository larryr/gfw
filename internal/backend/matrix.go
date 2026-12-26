package backend

// Cap is a feature-matrix cell from docs/spec/04-backends.md.
type Cap string

const (
	CapYes     Cap = "yes"
	CapPartial Cap = "partial"
	CapNo      Cap = "no"
	CapLater   Cap = "later"
	CapNA      Cap = "n/a"
)

// Feature is one IR capability × target.
type Feature struct {
	Name  string
	Linux Cap
	ROS   Cap
	Note  string
}

// Matrix is the Branch 3 capability table. IPv6 NAT stays "no" until a
// golden plus a Branch 4 packet test proves it (spec 04 §5).
func Matrix() []Feature {
	return []Feature{
		{"IPv4 filter allow/drop/reject", CapYes, CapYes, ""},
		{"IPv6 filter allow/drop/reject", CapYes, CapYes, ""},
		{"Two-way <>", CapYes, CapYes, ""},
		{"Established/related default", CapYes, CapYes, ""},
		{"IPv4 masquerade", CapYes, CapYes, ""},
		{"IPv4 SNAT to address", CapYes, CapYes, ""},
		{"IPv4 DNAT / port forward", CapYes, CapYes, ""},
		{"IPv6 NAT / NPTv6", CapNo, CapNo, "partial in spec; Branch 3 keeps no until proven"},
		{"Address lists / sets", CapYes, CapYes, ""},
		{"Port ranges and lists", CapYes, CapYes, ""},
		{"icmp / icmpv6", CapYes, CapYes, ""},
		{"Interfaces + addresses", CapYes, CapYes, ""},
		{"VLANs", CapYes, CapYes, ""},
		{"Static routes v4/v6", CapYes, CapYes, ""},
		{"Default route", CapYes, CapYes, ""},
		{"Forwarding sysctl / ROS ip settings", CapYes, CapYes, ""},
		{"Logging option", CapYes, CapYes, ""},
		{"ignore interface", CapYes, CapYes, ""},
		{"Management lockout (compile-time)", CapYes, CapYes, "IR check, both targets"},
		{"native escape hatch", CapYes, CapYes, ""},
		{"qos / tc / queues", CapLater, CapLater, ""},
		{"Dynamic routing (OSPF/BGP)", CapNo, CapNo, ""},
		{"iptables native", CapNo, CapNo, ""},
		{"RouterOS API apply", CapNA, CapNo, "v1 emits .rsc only"},
	}
}

// LinuxIPv6NAT is false while the matrix cell is no.
func LinuxIPv6NAT() bool { return false }

// ROSIPv6NAT is false while the matrix cell is no.
func ROSIPv6NAT() bool { return false }

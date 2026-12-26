package vm

// BranchFabric is Scenario B: HQ Linux + Branch CHR on a transit bridge.
func BranchFabric() *Fabric {
	return &Fabric{
		Bridges: []string{
			"gfwbr-q-wan", "gfwbr-q-corp", "gfwbr-q-dmz", "gfwbr-tr",
			"gfwbr-b-wan", "gfwbr-b-lan", "gfwbr-mgmt",
		},
		Taps: []TapLink{
			{"gfwt-q-wan", "gfwbr-q-wan"},
			{"gfwt-q-corp", "gfwbr-q-corp"},
			{"gfwt-q-dmz", "gfwbr-q-dmz"},
			{"gfwt-q-tr", "gfwbr-tr"},
			{"gfwt-q-mgmt", "gfwbr-mgmt"},
			{"gfwt-b-wan", "gfwbr-b-wan"},
			{"gfwt-b-lan", "gfwbr-b-lan"},
			{"gfwt-b-tr", "gfwbr-tr"},
			{"gfwt-b-mgmt", "gfwbr-mgmt"},
		},
		Endpoints: []Endpoint{
			{NS: "gfw-q-corp", Bridge: "gfwbr-q-corp", VethNS: "gfwv-q-corp", VethBR: "gfwb-q-corp",
				V4: "10.10.0.20/24", V6: "2001:db8:10::20/64", GW4: "10.10.0.1", GW6: "2001:db8:10::1",
				Routes: []PeerRoute{
					{Prefix: "10.20.0.0/24", Via: "10.10.0.1"},
					{Prefix: "2001:db8:20::/64", Via: "2001:db8:10::1", IPv6: true},
				}},
			{NS: "gfw-q-dmz", Bridge: "gfwbr-q-dmz", VethNS: "gfwv-q-dmz", VethBR: "gfwb-q-dmz",
				V4: "10.10.10.20/24", V6: "2001:db8:10:10::20/64", GW4: "10.10.10.1", GW6: "2001:db8:10:10::1"},
			{NS: "gfw-q-wan", Bridge: "gfwbr-q-wan", VethNS: "gfwv-q-wan", VethBR: "gfwb-q-wan",
				V4: "203.0.113.1/24", V6: "2001:db8:1::1/64",
				Routes: []PeerRoute{
					{Prefix: "10.10.0.0/24", Via: "203.0.113.2"},
					{Prefix: "10.10.10.0/24", Via: "203.0.113.2"},
					{Prefix: "10.20.0.0/24", Via: "203.0.113.2"},
				}},
			{NS: "gfw-b-lan", Bridge: "gfwbr-b-lan", VethNS: "gfwv-b-lan", VethBR: "gfwb-b-lan",
				V4: "10.20.0.20/24", V6: "2001:db8:20::20/64", GW4: "10.20.0.1", GW6: "2001:db8:20::1"},
			{NS: "gfw-b-wan", Bridge: "gfwbr-b-wan", VethNS: "gfwv-b-wan", VethBR: "gfwb-b-wan",
				V4: "198.51.100.1/24", V6: "2001:db8:2::1/64"},
			{NS: "gfw-s-mgmt", Bridge: "gfwbr-mgmt", VethNS: "gfwv-s-mgmt", VethBR: "gfwb-s-mgmt",
				V4: "192.0.2.10/24"},
		},
	}
}

// RunBranchSuite exercises multi-hop HQ <-> Branch packets.
func RunBranchSuite() []SuiteResult {
	var out []SuiteResult
	out = append(out, tcpAllow("B-01", "gfw-b-lan", "gfw-q-corp", "10.10.0.20:445", "branch LAN -> HQ SMB multi-hop"))
	out = append(out, tcpDeny("B-02", "gfw-b-lan", "gfw-q-corp", "10.10.0.20:80", "branch LAN -> HQ forbidden port"))
	out = append(out, tcpAllow("B-03", "gfw-q-corp", "gfw-b-lan", "10.20.0.20:443", "HQ LAN -> branch allowed"))
	out = append(out, tcpDeny("B-04", "gfw-b-lan", "gfw-q-dmz", "10.10.10.20:443", "branch LAN -> HQ DMZ blocked"))
	out = append(out, tcpDNAT("B-05", "gfw-q-wan", "gfw-q-dmz", "203.0.113.2:443", "10.10.10.20:443", "WAN DNAT to HQ DMZ"))
	out = append(out, tcpDeny("B-06", "gfw-q-dmz", "gfw-q-corp", "10.10.0.20:445", "DMZ -> corp blocked"))
	out = append(out, tcpAllow("B-07", "gfw-b-lan", "gfw-b-wan", "198.51.100.1:18080", "branch LAN -> branch WAN"))
	out = append(out, tcpMasq("B-08", "gfw-q-corp", "gfw-q-wan", "203.0.113.1:18082", "203.0.113.2"))
	out = append(out, tcpAllow6("B-09", "gfw-b-lan", "gfw-q-corp", "[2001:db8:10::20]:443", "IPv6 branch -> HQ HTTPS"))
	return out
}

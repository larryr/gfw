package vm

// HomeFabric is the Scenario A multi-zone home lab.
func HomeFabric() *Fabric {
	return &Fabric{
		Bridges: []string{"gfwbr-h-wan", "gfwbr-h-lan", "gfwbr-h-iot", "gfwbr-h-gst", "gfwbr-h-mgmt"},
		Taps: []TapLink{
			{"gfwt-h-wan", "gfwbr-h-wan"},
			{"gfwt-h-lan", "gfwbr-h-lan"},
			{"gfwt-h-iot", "gfwbr-h-iot"},
			{"gfwt-h-gst", "gfwbr-h-gst"},
			{"gfwt-h-mgmt", "gfwbr-h-mgmt"},
		},
		Endpoints: []Endpoint{
			{NS: "gfw-h-lan", Bridge: "gfwbr-h-lan", VethNS: "gfwv-h-lan", VethBR: "gfwb-h-lan",
				V4: "10.0.10.20/24", V6: "2001:db8:10::20/64", GW4: "10.0.10.1", GW6: "2001:db8:10::1"},
			{NS: "gfw-h-iot", Bridge: "gfwbr-h-iot", VethNS: "gfwv-h-iot", VethBR: "gfwb-h-iot",
				V4: "10.0.20.20/24", V6: "2001:db8:20::20/64", GW4: "10.0.20.1", GW6: "2001:db8:20::1"},
			{NS: "gfw-h-gst", Bridge: "gfwbr-h-gst", VethNS: "gfwv-h-gst", VethBR: "gfwb-h-gst",
				V4: "10.0.30.20/24", V6: "2001:db8:30::20/64", GW4: "10.0.30.1", GW6: "2001:db8:30::1"},
			{NS: "gfw-h-wan", Bridge: "gfwbr-h-wan", VethNS: "gfwv-h-wan", VethBR: "gfwb-h-wan",
				V4: "203.0.113.1/24", V6: "2001:db8:1::1/64",
				Routes: []PeerRoute{
					{Prefix: "10.0.10.0/24", Via: "203.0.113.2"},
					{Prefix: "10.0.20.0/24", Via: "203.0.113.2"},
					{Prefix: "10.0.30.0/24", Via: "203.0.113.2"},
					{Prefix: "2001:db8:10::/64", Via: "2001:db8:1::2", IPv6: true},
				}},
			{NS: "gfw-h-mgmt", Bridge: "gfwbr-h-mgmt", VethNS: "gfwv-h-mgmt", VethBR: "gfwb-h-mgmt",
				V4: "192.0.2.10/24"},
		},
	}
}

// RunHomeSuite exercises Scenario A packet policy.
func RunHomeSuite(mgmtSSH *SSHTarget) []SuiteResult {
	var out []SuiteResult
	out = append(out, tcpAllow("A-01", "gfw-h-lan", "gfw-h-wan", "203.0.113.1:18080", "lan->wan IPv4"))
	out = append(out, tcpAllow("A-02", "gfw-h-lan", "gfw-h-iot", "10.0.20.20:18080", "lan->iot IPv4"))
	out = append(out, tcpDeny("A-03", "gfw-h-iot", "gfw-h-lan", "10.0.10.20:18081", "iot->lan blocked"))
	out = append(out, tcpDeny("A-04", "gfw-h-gst", "gfw-h-lan", "10.0.10.20:18082", "guest->lan blocked"))
	out = append(out, tcpAllow("A-05", "gfw-h-gst", "gfw-h-wan", "203.0.113.1:443", "guest->wan HTTPS"))
	out = append(out, tcpDeny("A-06", "gfw-h-gst", "gfw-h-wan", "203.0.113.1:22", "guest->wan SSH blocked"))
	out = append(out, tcpMasq("A-07", "gfw-h-lan", "gfw-h-wan", "203.0.113.1:18082", "203.0.113.2"))
	out = append(out, tcpDNAT("A-08", "gfw-h-wan", "gfw-h-lan", "203.0.113.2:443", "10.0.10.20:443", "DNAT HTTPS to lan host"))
	out = append(out, tcpAllow6("A-09", "gfw-h-lan", "gfw-h-wan", "[2001:db8:1::1]:18080", "lan->wan IPv6"))
	out = append(out, tcpDeny("A-10", "gfw-h-wan", "gfw-h-lan", "10.0.10.20:18083", "wan->lan blocked"))
	if mgmtSSH != nil {
		out = append(out, runP07(*mgmtSSH))
		out[len(out)-1].ID = "A-11"
	}
	return out
}

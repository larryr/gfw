package vm

// CloudFabric is Scenario C: on-prem GW + cloud edge on a transit bridge.
func CloudFabric() *Fabric {
	return &Fabric{
		Bridges: []string{
			"gfwbr-o-lan", "gfwbr-o-wan", "gfwbr-ctr",
			"gfwbr-c-wan", "gfwbr-c-app", "gfwbr-c-db", "gfwbr-mgmt",
		},
		Taps: []TapLink{
			{"gfwt-o-lan", "gfwbr-o-lan"},
			{"gfwt-o-tr", "gfwbr-ctr"},
			{"gfwt-o-wan", "gfwbr-o-wan"},
			{"gfwt-o-mgmt", "gfwbr-mgmt"},
			{"gfwt-c-wan", "gfwbr-c-wan"},
			{"gfwt-c-app", "gfwbr-c-app"},
			{"gfwt-c-db", "gfwbr-c-db"},
			{"gfwt-c-tr", "gfwbr-ctr"},
			{"gfwt-c-mgmt", "gfwbr-mgmt"},
		},
		Endpoints: []Endpoint{
			{NS: "gfw-o-lan", Bridge: "gfwbr-o-lan", VethNS: "gfwv-o-lan", VethBR: "gfwb-o-lan",
				V4: "10.40.0.20/24", V6: "2001:db8:40::20/64", GW4: "10.40.0.1", GW6: "2001:db8:40::1"},
			{NS: "gfw-o-wan", Bridge: "gfwbr-o-wan", VethNS: "gfwv-o-wan", VethBR: "gfwb-o-wan",
				V4: "198.51.100.1/24", V6: "2001:db8:2::1/64"},
			{NS: "gfw-c-app", Bridge: "gfwbr-c-app", VethNS: "gfwv-c-app", VethBR: "gfwb-c-app",
				V4: "10.50.10.20/24", V6: "2001:db8:50:10::20/64", GW4: "10.50.10.1", GW6: "2001:db8:50:10::1"},
			{NS: "gfw-c-db", Bridge: "gfwbr-c-db", VethNS: "gfwv-c-db", VethBR: "gfwb-c-db",
				V4: "10.50.20.20/24", V6: "2001:db8:50:20::20/64", GW4: "10.50.20.1", GW6: "2001:db8:50:20::1"},
			{NS: "gfw-c-wan", Bridge: "gfwbr-c-wan", VethNS: "gfwv-c-wan", VethBR: "gfwb-c-wan",
				V4: "203.0.113.1/24", V6: "2001:db8:1::1/64",
				Routes: []PeerRoute{
					{Prefix: "10.50.10.0/24", Via: "203.0.113.2"},
					{Prefix: "10.50.20.0/24", Via: "203.0.113.2"},
					{Prefix: "10.40.0.0/24", Via: "203.0.113.2"},
				}},
			{NS: "gfw-s-mgmt", Bridge: "gfwbr-mgmt", VethNS: "gfwv-s-mgmt", VethBR: "gfwb-s-mgmt",
				V4: "192.0.2.10/24"},
		},
	}
}

// RunCloudSuite exercises hybrid on-prem + cloud enforcement.
func RunCloudSuite() []SuiteResult {
	var out []SuiteResult
	out = append(out, tcpDNAT("C-01", "gfw-c-wan", "gfw-c-app", "203.0.113.2:443", "10.50.10.20:443", "Internet -> cloud app DNAT HTTPS"))
	out = append(out, tcpDeny("C-02", "gfw-c-wan", "gfw-c-db", "10.50.20.20:5432", "Internet -> cloud DB blocked"))
	out = append(out, tcpAllow("C-03", "gfw-o-lan", "gfw-c-app", "10.50.10.20:443", "on-prem LAN -> cloud app multi-hop"))
	out = append(out, tcpDeny("C-04", "gfw-o-lan", "gfw-c-db", "10.50.20.20:5432", "on-prem LAN -> cloud DB blocked"))
	out = append(out, tcpDeny("C-05", "gfw-c-db", "gfw-c-wan", "203.0.113.1:443", "cloud DB -> Internet blocked"))
	out = append(out, tcpAllow("C-06", "gfw-c-app", "gfw-c-db", "10.50.20.20:5432", "cloud app -> DB Postgres"))
	out = append(out, tcpAllow6("C-07", "gfw-o-lan", "gfw-c-app", "[2001:db8:50:10::20]:443", "IPv6 on-prem -> cloud app"))
	return out
}

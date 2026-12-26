package vm

// Multi-VM scenario names, addresses, and QEMU NIC maps.
// Addressing matches examples/ so labs apply the real example policies.

const (
	SSHPortHQ    = 2222
	SSHPortPeer  = 2223
	MACHomeIoT   = "52:54:00:67:66:10"
	MACHomeGuest = "52:54:00:67:66:11"
	MACHomeMgmt  = "52:54:00:67:66:12"
	MACHomeInet  = "52:54:00:67:66:13"
	MACHQWAN     = "52:54:00:67:67:01"
	MACHQCorp    = "52:54:00:67:67:02"
	MACHQDMZ     = "52:54:00:67:67:03"
	MACHQTransit = "52:54:00:67:67:04"
	MACHQMgmt    = "52:54:00:67:67:05"
	MACHQInet    = "52:54:00:67:67:06"
	MACBrMgmt    = "52:54:00:67:68:01"
	MACBrLAN     = "52:54:00:67:68:02"
	MACBrTransit = "52:54:00:67:68:03"
	MACBrWAN     = "52:54:00:67:68:04"
	MACOnLAN     = "52:54:00:67:69:01"
	MACOnTransit = "52:54:00:67:69:02"
	MACOnWAN     = "52:54:00:67:69:03"
	MACOnMgmt    = "52:54:00:67:69:04"
	MACOnInet    = "52:54:00:67:69:05"
	MACClWAN     = "52:54:00:67:6a:01"
	MACClApp     = "52:54:00:67:6a:02"
	MACClDB      = "52:54:00:67:6a:03"
	MACClTransit = "52:54:00:67:6a:04"
	MACClMgmt    = "52:54:00:67:6a:05"
	MACClInet    = "52:54:00:67:6a:06"
)

// HomeLinuxNICs is wan/lan/iot/guest/mgmt plus SLIRP bootstrap.
func HomeLinuxNICs() []NIC {
	return []NIC{
		{Name: "wan", MAC: MACWAN, Tap: "gfwt-h-wan"},
		{Name: "lan", MAC: MACLAN, Tap: "gfwt-h-lan"},
		{Name: "iot", MAC: MACHomeIoT, Tap: "gfwt-h-iot"},
		{Name: "guest", MAC: MACHomeGuest, Tap: "gfwt-h-gst"},
		{Name: "mgmt", MAC: MACHomeMgmt, Tap: "gfwt-h-mgmt"},
		{Name: "inet", MAC: MACHomeInet, Fwd: SSHPortHQ},
	}
}

// HomeLinuxCloudNICs pins Linux ifnames for the home lab.
func HomeLinuxCloudNICs() []CloudNIC {
	return []CloudNIC{
		{Key: "wan", MAC: MACWAN, IfName: "eth0"},
		{Key: "lan", MAC: MACLAN, IfName: "eth1"},
		{Key: "iot", MAC: MACHomeIoT, IfName: "eth2"},
		{Key: "guest", MAC: MACHomeGuest, IfName: "eth3"},
		{Key: "mgmt", MAC: MACHomeMgmt, IfName: "eth4"},
		{Key: "inet", MAC: MACHomeInet, IfName: "eth5", DHCP: true},
	}
}

// HomeCHRNICs is mgmt, lan, wan, iot, guest (ether1..ether5).
func HomeCHRNICs() []NIC {
	return []NIC{
		{Name: "mgmt", MAC: MACHomeMgmt, Tap: "gfwt-h-mgmt"},
		{Name: "lan", MAC: MACLAN, Tap: "gfwt-h-lan"},
		{Name: "wan", MAC: MACWAN, Tap: "gfwt-h-wan"},
		{Name: "iot", MAC: MACHomeIoT, Tap: "gfwt-h-iot"},
		{Name: "guest", MAC: MACHomeGuest, Tap: "gfwt-h-gst"},
	}
}

// HQLinuxNICs is the HQ router NIC map.
func HQLinuxNICs() []NIC {
	return []NIC{
		{Name: "wan", MAC: MACHQWAN, Tap: "gfwt-q-wan"},
		{Name: "corp", MAC: MACHQCorp, Tap: "gfwt-q-corp"},
		{Name: "dmz", MAC: MACHQDMZ, Tap: "gfwt-q-dmz"},
		{Name: "transit", MAC: MACHQTransit, Tap: "gfwt-q-tr"},
		{Name: "mgmt", MAC: MACHQMgmt, Tap: "gfwt-q-mgmt"},
		{Name: "inet", MAC: MACHQInet, Fwd: SSHPortHQ},
	}
}

// HQLinuxCloudNICs pins HQ Linux ifnames.
func HQLinuxCloudNICs() []CloudNIC {
	return []CloudNIC{
		{Key: "wan", MAC: MACHQWAN, IfName: "eth0"},
		{Key: "corp", MAC: MACHQCorp, IfName: "eth1"},
		{Key: "dmz", MAC: MACHQDMZ, IfName: "eth2"},
		{Key: "transit", MAC: MACHQTransit, IfName: "eth3"},
		{Key: "mgmt", MAC: MACHQMgmt, IfName: "eth4"},
		{Key: "inet", MAC: MACHQInet, IfName: "eth5", DHCP: true},
	}
}

// BranchCHRNICs is mgmt, lan, transit, wan (ether1..ether4).
func BranchCHRNICs() []NIC {
	return []NIC{
		{Name: "mgmt", MAC: MACBrMgmt, Tap: "gfwt-b-mgmt"},
		{Name: "lan", MAC: MACBrLAN, Tap: "gfwt-b-lan"},
		{Name: "transit", MAC: MACBrTransit, Tap: "gfwt-b-tr"},
		{Name: "wan", MAC: MACBrWAN, Tap: "gfwt-b-wan"},
	}
}

// OnPremLinuxNICs is the on-prem gateway NIC map.
func OnPremLinuxNICs() []NIC {
	return []NIC{
		{Name: "lan", MAC: MACOnLAN, Tap: "gfwt-o-lan"},
		{Name: "transit", MAC: MACOnTransit, Tap: "gfwt-o-tr"},
		{Name: "wan", MAC: MACOnWAN, Tap: "gfwt-o-wan"},
		{Name: "mgmt", MAC: MACOnMgmt, Tap: "gfwt-o-mgmt"},
		{Name: "inet", MAC: MACOnInet, Fwd: SSHPortHQ},
	}
}

// OnPremCloudNICs pins on-prem Linux ifnames.
func OnPremCloudNICs() []CloudNIC {
	return []CloudNIC{
		{Key: "lan", MAC: MACOnLAN, IfName: "eth0"},
		{Key: "transit", MAC: MACOnTransit, IfName: "eth1"},
		{Key: "wan", MAC: MACOnWAN, IfName: "eth2"},
		{Key: "mgmt", MAC: MACOnMgmt, IfName: "eth3"},
		{Key: "inet", MAC: MACOnInet, IfName: "eth4", DHCP: true},
	}
}

// CloudEdgeLinuxNICs is the cloud gateway NIC map.
func CloudEdgeLinuxNICs() []NIC {
	return []NIC{
		{Name: "wan", MAC: MACClWAN, Tap: "gfwt-c-wan"},
		{Name: "app", MAC: MACClApp, Tap: "gfwt-c-app"},
		{Name: "db", MAC: MACClDB, Tap: "gfwt-c-db"},
		{Name: "transit", MAC: MACClTransit, Tap: "gfwt-c-tr"},
		{Name: "mgmt", MAC: MACClMgmt, Tap: "gfwt-c-mgmt"},
		{Name: "inet", MAC: MACClInet, Fwd: SSHPortPeer},
	}
}

// CloudEdgeCloudNICs pins cloud-edge Linux ifnames.
func CloudEdgeCloudNICs() []CloudNIC {
	return []CloudNIC{
		{Key: "wan", MAC: MACClWAN, IfName: "eth0"},
		{Key: "app", MAC: MACClApp, IfName: "eth1"},
		{Key: "db", MAC: MACClDB, IfName: "eth2"},
		{Key: "transit", MAC: MACClTransit, IfName: "eth3"},
		{Key: "mgmt", MAC: MACClMgmt, IfName: "eth4"},
		{Key: "inet", MAC: MACClInet, IfName: "eth5", DHCP: true},
	}
}

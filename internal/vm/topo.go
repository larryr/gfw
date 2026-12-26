package vm

// Spec 06 topology. Same L3 plan for Linux DUT, CHR DUT, and netns smoke.
const (
	NSDUT  = "gfw-dut"
	NSLAN  = "gfw-lan"
	NSWAN  = "gfw-wan"
	NSMGMT = "gfw-mgmt"

	BrLAN  = "gfwbr-lan"
	BrWAN  = "gfwbr-wan"
	BrMGMT = "gfwbr-mgmt"

	TapLAN  = "gfwtap-lan"
	TapWAN  = "gfwtap-wan"
	TapMGMT = "gfwtap-mgmt"

	DUTWAN4  = "203.0.113.2"
	DUTWAN6  = "2001:db8:1::2"
	DUTLAN4  = "10.0.10.1"
	DUTLAN6  = "2001:db8:10::1"
	DUTMGMT4 = "192.0.2.1"

	LANClient4 = "10.0.10.20"
	LANClient6 = "2001:db8:10::20"
	WANPeer4   = "203.0.113.1"
	WANPeer6   = "2001:db8:1::1"
	MGMTClient = "192.0.2.10"

	LANPrefix4 = "10.0.10.0/24"
	LANPrefix6 = "2001:db8:10::/64"
	WANPrefix4 = "203.0.113.0/24"
	WANPrefix6 = "2001:db8:1::/64"
	MGMTPrefix = "192.0.2.0/24"

	MACMgmt = "52:54:00:67:66:00"
	MACLAN  = "52:54:00:67:66:01"
	MACWAN  = "52:54:00:67:66:02"
	MACInet = "52:54:00:67:66:03"

	LinuxWAN  = "eth0"
	LinuxLAN  = "eth1"
	LinuxMGMT = "eth2"
	LinuxInet = "eth3"

	CHRMGMT = "ether1"
	CHRLAN  = "ether2"
	CHRWAN  = "ether3"

	SSHUserLinux = "gfw"
	SSHUserCHR   = "admin"
	CHRPassword  = "gfwlab-chr"
	SSHPortFwd   = 2222
)

// LinuxIfaces maps role to the Linux guest device names used by lab policies.
func LinuxIfaces() map[string]string {
	return map[string]string{"wan": LinuxWAN, "lan": LinuxLAN, "mgmt": LinuxMGMT}
}

// CHRIfaces maps role to RouterOS ethernet names (QEMU NIC order).
func CHRIfaces() map[string]string {
	return map[string]string{"mgmt": CHRMGMT, "lan": CHRLAN, "wan": CHRWAN}
}

package diag

// Stable diagnostic codes. Never renumber; deprecate in place.
const (
	ELexChar       = "E-LEX-CHAR"
	ELexString     = "E-LEX-STRING"
	ELexUTF8       = "E-LEX-UTF8"
	ELexNumber     = "E-LEX-NUMBER"
	ESynUnexpected = "E-SYN-UNEXPECTED"
	ESynSection    = "E-SYN-SECTION"
	ESynDup        = "E-SYN-DUP"
	ESynEmpty      = "E-SYN-EMPTY"
	ESynInclude    = "E-SYN-INCLUDE"
	ESynNest       = "E-SYN-NEST"
	ESynNative     = "E-SYN-NATIVE"
	ESynV6Port     = "E-SYN-V6PORT"
	ESynIdent      = "E-SYN-IDENT"
	ESyn2020       = "E-SYN-2020"
	ESynOption     = "E-SYN-OPTION"

	ESemName        = "E-SEM-NAME"
	ESemDup         = "E-SEM-DUP"
	ESemCycle       = "E-SEM-CYCLE"
	ESemFamily      = "E-SEM-FAMILY"
	ESemCIDR        = "E-SEM-CIDR"
	ESemPort        = "E-SEM-PORT"
	ESemRange       = "E-SEM-RANGE"
	ESemVLAN        = "E-SEM-VLAN"
	ESemRoute       = "E-SEM-ROUTE"
	ESemIfOverlap   = "E-SEM-IFOVERLAP"
	ESemNATConflict = "E-SEM-NATCONFLICT"
	ESemLockout     = "E-SEM-LOCKOUT"
	ESemOption      = "E-SEM-OPTION"
	ESemAddr        = "E-SEM-ADDR"

	WSemHostBits = "W-SEM-HOSTBITS"
	WSemShadow   = "W-SEM-SHADOW"
	WSemOverlap  = "W-SEM-OVERLAP"
	WSemNAT      = "W-SEM-NAT"
	WSemDNAT     = "W-SEM-DNAT"
	WSemNoMgmt   = "W-SEM-NOMGMT"
	WSemUnused   = "W-SEM-UNUSED"
	WSemQoS      = "W-SEM-QOS"
	WSemV6Ambig  = "W-SEM-V6AMBIG"

	ETgtUnsup   = "E-TGT-UNSUP"
	ETgtBackend = "E-TGT-BACKEND"
	WTgtLater   = "W-TGT-LATER"
)

// Catalog is the learn/diagnostics listing.
func Catalog() []struct{ Code, Meaning string } {
	return []struct{ Code, Meaning string }{
		{ELexChar, "illegal character"},
		{ELexString, "unterminated or invalid string"},
		{ELexUTF8, "invalid UTF-8 in source"},
		{ESynUnexpected, "unexpected token"},
		{ESynSection, "unknown or malformed section"},
		{ESynDup, "duplicate section"},
		{ESynEmpty, "empty compilation unit"},
		{ESynInclude, "include cycle, missing file, or absolute path"},
		{ESynNest, "nested sequence"},
		{ESynNative, "untagged or iptables native block"},
		{ESynV6Port, "IPv6 address with port requires brackets"},
		{ESyn2020, "2020 syntax; see gfw learn migrate"},
		{ESemName, "undefined name"},
		{ESemDup, "duplicate symbol"},
		{ESemCycle, "alias cycle"},
		{ESemFamily, "IPv4/IPv6 family mismatch"},
		{ESemCIDR, "invalid prefix length"},
		{ESemPort, "port out of range"},
		{ESemRange, "range low > high"},
		{ESemVLAN, "VLAN id out of 1..4094"},
		{ESemRoute, "invalid route"},
		{ESemIfOverlap, "overlapping interface prefixes"},
		{ESemNATConflict, "contradictory DNAT translations"},
		{ESemLockout, "management flow would be dropped"},
		{WSemHostBits, "host bits set in prefix; masked"},
		{WSemShadow, "rule is shadowed and never fires"},
		{WSemOverlap, "overlapping rules with different actions"},
		{WSemNAT, "overlapping SNAT with different translations"},
		{WSemDNAT, "DNAT match may never hit"},
		{WSemNoMgmt, "mgmt lockout guard is unset"},
		{WSemUnused, "unused alias or interface"},
		{WSemQoS, "qos section is reserved"},
		{ETgtUnsup, "feature not supported on target"},
		{ETgtBackend, "backend not available in this build"},
	}
}

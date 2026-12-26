package vm

// Case is one packet or control-plane check from spec 06.
type Case struct {
	ID       string
	Title    string
	Linux    bool
	CHR      bool
	NeedsVM  bool
	NeedsNet bool
}

// Cases is the shared P-01..P-10 list (R-VM-09).
func Cases() []Case {
	return []Case{
		{ID: "P-01", Title: "lan to wan IPv4 allow", Linux: true, CHR: true, NeedsVM: true, NeedsNet: true},
		{ID: "P-02", Title: "wan to lan IPv4 deny/reject", Linux: true, CHR: true, NeedsVM: true, NeedsNet: true},
		{ID: "P-03", Title: "lan to wan IPv6 allow", Linux: true, CHR: true, NeedsVM: true, NeedsNet: true},
		{ID: "P-04", Title: "wan to lan IPv6 deny", Linux: true, CHR: true, NeedsVM: true, NeedsNet: true},
		{ID: "P-05", Title: "masquerade source is DUT wan", Linux: true, CHR: true, NeedsVM: true, NeedsNet: true},
		{ID: "P-06", Title: "DNAT published port reaches lan host", Linux: true, CHR: true, NeedsVM: true, NeedsNet: true},
		{ID: "P-07", Title: "mgmt SSH still works after apply", Linux: true, CHR: true, NeedsVM: true, NeedsNet: true},
		{ID: "P-08", Title: "mgmt lockout fails check", Linux: true, CHR: true, NeedsVM: false, NeedsNet: false},
		{ID: "P-09", Title: "apply second policy and retest", Linux: true, CHR: true, NeedsVM: true, NeedsNet: true},
		{ID: "P-10", Title: "linux nft atomic rollback", Linux: true, CHR: false, NeedsVM: true, NeedsNet: true},
	}
}

// CasesFor filters the shared list by target name linux|chr|mikrotik|routeros.
func CasesFor(target string) []Case {
	var out []Case
	for _, c := range Cases() {
		switch target {
		case "linux":
			if c.Linux {
				out = append(out, c)
			}
		case "chr", "mikrotik", "routeros":
			if c.CHR {
				out = append(out, c)
			}
		}
	}
	return out
}

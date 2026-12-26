package syntax

// File is one compilation unit after @include expansion.
type File struct {
	Path     string
	Includes []Include
	Options  *OptionsSec
	Ifaces   *IfaceSec
	Aliases  *AliasSec
	Firewall *FirewallSec
	Routes   *RouteSec
	QoS      *QoSSec
	Defaults *DefaultsSec
	Native   []NativeSec
}

type Include struct {
	Path string
	Pos  Pos
}

type OptionsSec struct {
	Pos   Pos
	Stmts []OptionStmt
}

type OptionStmt struct {
	Key   string
	Value string
	Mgmt  *MgmtSpec
	Pos   Pos
}

type MgmtSpec struct {
	Src   Endpoint
	Dst   Endpoint
	Proto string
	Pos   Pos
}

type IfaceSec struct {
	Pos   Pos
	Items []IfaceStmt
}

type IfaceStmt struct {
	Name    string
	Device  string
	VLAN    int
	HasVLAN bool
	None    bool
	Ignore  bool
	Addrs   []AddrLit
	Pos     Pos
}

type AliasSec struct {
	Pos   Pos
	Items []AliasStmt
}

type AliasStmt struct {
	Name string
	RHS  AliasRHS
	Pos  Pos
}

type AliasRHS struct {
	Kind  string // host, range, list
	Addr  AddrLit
	From  AddrLit
	To    AddrLit
	Elems []AliasRHS
	Name  string
	Pos   Pos
}

type FirewallSec struct {
	Pos   Pos
	Items []FWItem
}

type FWItem struct {
	Seq  bool
	Stmt *FWStmt
	Body []FWStmt
	Pos  Pos
}

type FWStmt struct {
	Src   Endpoint
	Dst   Endpoint
	Op    string // > <> / //
	SNAT  *NATLit
	DNAT  *NATLit
	Ports PortLit
	Proto []string
	Pos   Pos
}

type NATLit struct {
	Masq bool
	Host AddrOrName
	Port int
	Pos  Pos
}

type AddrOrName struct {
	Name string
	Addr AddrLit
	Pos  Pos
}

type Endpoint struct {
	Any   bool
	Local bool
	Name  string
	Addr  AddrLit
	Ports PortLit
	Pos   Pos
}

type AddrLit struct {
	Text   string
	Prefix int // -1 if host
	Family int // 4 or 6
	Pos    Pos
}

type PortLit struct {
	Any   bool
	Items []PortItem
	Pos   Pos
}

type PortItem struct {
	Lo, Hi int
	Pos    Pos
}

type RouteSec struct {
	Pos   Pos
	Items []RouteStmt
}

type RouteStmt struct {
	Default   bool
	Default6  bool
	Dst       AddrLit
	Via       AddrOrName
	Dev       string
	Metric    int
	HasMetric bool
	Pos       Pos
}

type QoSSec struct {
	Pos   Pos
	Items []QoSStmt
}

type QoSStmt struct {
	Name string
	Rate string
	Pos  Pos
}

type DefaultsSec struct {
	Pos   Pos
	Items []DefaultStmt
}

type DefaultStmt struct {
	Family string // "", ipv4, ipv6
	Action string // drop, reject
	Proto  []string
	Pos    Pos
}

type NativeSec struct {
	Target string
	Lines  []string
	Pos    Pos
}

// FlattenRules returns firewall statements in source order, sequences expanded.
func (f *File) FlattenRules() []FWStmt {
	if f == nil || f.Firewall == nil {
		return nil
	}
	var out []FWStmt
	for _, it := range f.Firewall.Items {
		if it.Seq {
			out = append(out, it.Body...)
			continue
		}
		if it.Stmt != nil {
			out = append(out, *it.Stmt)
		}
	}
	return out
}

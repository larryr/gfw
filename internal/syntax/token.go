package syntax

// Kind is a lexical token class.
type Kind int

const (
	EOF Kind = iota
	Newline
	Ident
	Int
	IPv4
	IPv6
	String
	Comment

	// keywords
	KwOptions
	KwInterfaces
	KwAliases
	KwFirewall
	KwRoutes
	KwQoS
	KwDefaults
	KwNative
	KwLinux
	KwRouterOS
	KwLocal
	KwTCP
	KwUDP
	KwICMP
	KwICMPv6
	KwVLAN
	KwVia
	KwDev
	KwMetric
	KwMgmt
	KwYes
	KwNo
	KwDrop
	KwReject
	KwAccept
	KwEstablished
	KwForwarding
	KwStrict
	KwNone
	KwIgnore
	KwDefault
	KwDefault6
	KwIPv4
	KwIPv6
	KwPort
	KwInclude
	KwRate

	// operators and punctuation
	Allow  // >
	TwoWay // <>
	Drop   // /
	Reject // //
	Star   // *
	At     // @
	LBrace
	RBrace
	LParen
	RParen
	LBrack
	RBrack
	Colon
	Hyphen
	Comma
	Dot
	Arrow // ->
	Slash // used only when not drop; lexer emits Drop for /
)

var kindName = map[Kind]string{
	EOF: "EOF", Newline: "newline", Ident: "ident", Int: "int",
	IPv4: "ipv4", IPv6: "ipv6", String: "string",
	KwOptions: "options", KwInterfaces: "interfaces", KwAliases: "aliases",
	KwFirewall: "firewall", KwRoutes: "routes", KwQoS: "qos",
	KwDefaults: "defaults", KwNative: "native", KwLinux: "linux",
	KwRouterOS: "routeros", KwLocal: "local", KwTCP: "tcp", KwUDP: "udp",
	KwICMP: "icmp", KwICMPv6: "icmpv6", KwVLAN: "vlan", KwVia: "via",
	KwDev: "dev", KwMetric: "metric", KwMgmt: "mgmt", KwYes: "yes",
	KwNo: "no", KwDrop: "drop", KwReject: "reject", KwAccept: "accept",
	KwEstablished: "established", KwForwarding: "forwarding", KwStrict: "strict",
	KwNone: "none", KwIgnore: "ignore", KwDefault: "default", KwDefault6: "default6",
	KwIPv4: "ipv4", KwIPv6: "ipv6", KwPort: "port", KwInclude: "include",
	KwRate: "rate",
	Allow:  ">", TwoWay: "<>", Drop: "/", Reject: "//", Star: "*", At: "@",
	LBrace: "{", RBrace: "}", LParen: "(", RParen: ")", LBrack: "[", RBrack: "]",
	Colon: ":", Hyphen: "-", Comma: ",", Dot: ".", Arrow: "->",
}

func (k Kind) String() string {
	if s, ok := kindName[k]; ok {
		return s
	}
	return "token"
}

func (k Kind) IsKeyword() bool { return k >= KwOptions && k <= KwRate }

// Token is one lexeme with span.
type Token struct {
	Kind Kind
	Lit  string
	Pos  Pos
}

func (t Token) String() string {
	if t.Lit != "" && t.Kind != t.Kind.keywordLit() {
		return t.Kind.String() + "(" + t.Lit + ")"
	}
	return t.Kind.String()
}

func (k Kind) keywordLit() Kind { return k }

var keywords = map[string]Kind{
	"options": KwOptions, "interfaces": KwInterfaces, "aliases": KwAliases,
	"firewall": KwFirewall, "routes": KwRoutes, "qos": KwQoS,
	"defaults": KwDefaults, "native": KwNative, "linux": KwLinux,
	"routeros": KwRouterOS, "local": KwLocal, "tcp": KwTCP, "udp": KwUDP,
	"icmp": KwICMP, "icmpv6": KwICMPv6, "ipv6-icmp": KwICMPv6,
	"vlan": KwVLAN, "via": KwVia, "dev": KwDev, "metric": KwMetric,
	"mgmt": KwMgmt, "yes": KwYes, "no": KwNo, "drop": KwDrop,
	"reject": KwReject, "accept": KwAccept, "established": KwEstablished,
	"forwarding": KwForwarding, "strict": KwStrict, "none": KwNone,
	"ignore": KwIgnore, "default": KwDefault, "default6": KwDefault6,
	"ipv4": KwIPv4, "ipv6": KwIPv6, "port": KwPort, "include": KwInclude,
	"rate": KwRate,
}

// LookupIdent maps identifiers and reserved words.
func LookupIdent(s string) Kind {
	if k, ok := keywords[s]; ok {
		return k
	}
	return Ident
}

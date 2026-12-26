# S-02 — DSL grammar (gfw v2)

Satisfies: R-DSL-01..20, R-SEM-02, R-SEM-04, R-SEM-13  
Decisions: ADR-0002

## 1. Design notes

gfw v2 keeps Mignis operators and NAT sugar, keeps the 2020 sectioned
`.gfw` layout, and adds dual-stack, VLANs, routing, management lockout,
and target-tagged native blocks.

Statements are newline-terminated. `{` `}` delimit sections and
sequences. `#` starts a comment.

## 2. Lexical tokens

| Token | Pattern / meaning |
|-------|-------------------|
| IDENT | `[A-Za-z_][A-Za-z0-9_]*` |
| IPV4 | dotted quad |
| IPV4PREFIX | `IPV4 / 0..32` |
| IPV6 | RFC 4291 text form |
| IPV6PREFIX | `IPV6 / 0..128` |
| PORT | 1..65535 |
| STRING | `"..."` for `@include` paths |
| operators | `>` `<>` `/` `//` |
| punct | `{ } ( ) [ ] : - , . * @` |
| COMMENT | `#` … end of line |

Reserved words: `options` `interfaces` `aliases` `firewall` `routes`
`qos` `defaults` `native` `linux` `routeros` `local` `tcp` `udp` `icmp`
`icmpv6` `ipv6-icmp` `vlan` `via` `dev` `metric` `mgmt` `yes` `no`
`drop` `reject` `accept` `established` `forwarding` `strict`.

`ipv6-icmp` is an alias of `icmpv6`.

## 3. EBNF

```
policy        := { include | section } ;
include       := "@include" STRING ;

section       := options_sec | interfaces_sec | aliases_sec
               | firewall_sec | routes_sec | qos_sec
               | defaults_sec | native_sec ;

options_sec   := "options" "{" { option_stmt } "}" ;
option_stmt   := IDENT value
               | "mgmt" mgmt_spec ;
value         := IDENT | IPV4 | IPV6 | "yes" | "no" | PORT ;
mgmt_spec     := endpoint "->" endpoint [ proto ] ;
(* endpoint: local | IDENT | address, optional port *)

interfaces_sec := "interfaces" "{" { iface_stmt } "}" ;
iface_stmt    := IDENT device [ "vlan" INT ] prefix_list [ "ignore" ] ;
device        := IDENT ;   (* eth0, ether1, vlan10, ... *)
prefix_list   := prefix { prefix } | "none" ;
prefix        := IPV4PREFIX | IPV6PREFIX | IPV4 | IPV6 ;

aliases_sec   := "aliases" "{" { alias_stmt } "}" ;
alias_stmt    := IDENT alias_rhs ;
alias_rhs     := host_or_net | range | list ;
range         := address "-" address ;
list          := "(" alias_elem { "," alias_elem } ")" ;
alias_elem    := IDENT | host_or_net | range ;

firewall_sec  := "firewall" "{" { fw_item } "}" ;
fw_item       := fw_stmt | sequence ;
sequence      := "{" { fw_stmt } "}" ;   (* not nested *)
fw_stmt       := endpoint [ snat ] fw_op [ dnat ] endpoint
                 [ ":" ports ] [ proto ] ;
fw_op         := ">" | "<>" | "/" | "//" ;
snat          := "[" ( "." | host_or_net [ port_suffix ] ) "]" ;
dnat          := "[" ( host_or_net | IDENT ) [ port_suffix ] "]" ;
port_suffix   := ":" PORT | "port" PORT ;

routes_sec    := "routes" "{" { route_stmt } "}" ;
route_stmt    := ( prefix | "default" | "default6" )
                 "via" ( address | IDENT )
                 [ "dev" IDENT ] [ "metric" INT ] ;

qos_sec       := "qos" "{" { qos_stmt } "}" ;  (* reserved; parser accepts, checker may warn unimplemented *)
qos_stmt      := IDENT "rate" IDENT ;          (* placeholder shape; Branch 3 may refine via ADR *)

defaults_sec  := "defaults" "{" { default_stmt } "}" ;
default_stmt  := "*" ( "/" | "//" ) [ "*" ] [ proto ]
               | "ipv4" ( "drop" | "reject" )
               | "ipv6" ( "drop" | "reject" ) ;

native_sec    := "native" ( "linux" | "routeros" ) "{" { raw_line } "}" ;

endpoint      := "*" | "local" [ port_suffix ] | IDENT [ port_suffix ]
               | host_port ;
host_port     := IPV4 [ ":" PORT ]
               | IPV6
               | "[" IPV6 "]" ":" PORT ;
host_or_net   := IPV4 | IPV4PREFIX | IPV6 | IPV6PREFIX | range ;
ports         := PORT | PORT "-" PORT | "(" port_elem { "," port_elem } ")" ;
port_elem     := PORT | PORT "-" PORT ;
proto         := "tcp" | "udp" | "icmp" | "icmpv6" | "ipv6-icmp"
               | "(" proto { "," proto } ")" ;
address       := IPV4 | IPV6 ;
```

`INT` is a non-negative decimal integer (VLAN id 1..4094, metric, etc.).

## 4. Sections

### 4.1 `options`

Known keys:

| Key | Values | Default |
|-----|--------|---------|
| `established` | yes/no | yes |
| `logging` | yes/no | no |
| `forwarding` | yes/no | yes |
| `default_rules` | yes/no | yes (emit baseline conntrack/established) |
| `mgmt` | see EBNF | unset (lockout guard skipped with a warning) |

Unknown keys are errors (stricter than 2020, which ignored little).

### 4.2 `interfaces`

```
interfaces {
    wan   ether1           203.0.113.2/24  2001:db8:1::2/64
    lan   ether2 vlan 10   10.0.10.1/24    2001:db8:10::1/64
    mgmt  ether3           192.0.2.1/24
}
```

- Policy name (`wan`) is used in firewall/routes.
- `device` is the target ifname (Linux) or RouterOS interface.
- `vlan N` means a VLAN subinterface on `device`.
- Multiple prefixes = dual-stack on that L3 interface.
- `none` = no L3 address (bridge member, etc.).
- `ignore` = do not filter this interface (Mignis `ignore`).

### 4.3 `aliases`

Same as 2020: host, prefix, range, nested lists. v2 adds IPv6.

```
aliases {
    mypc     10.0.10.20
    mypc6    2001:db8:10::20
    servers  (mypc, 10.0.10.30-10.0.10.40)
    evil     2001:db8:ffff::/48
}
```

### 4.4 `firewall`

```
lan [.] > wan                         # masquerade out
wan > [wan:443] mypc:443 tcp          # DNAT
mypc6 > wan tcp                       # IPv6 allow
* / evil                              # drop
* // local:22 tcp                     # reject SSH? no: this rejects to local:22
* > local:22 tcp                      # allow SSH to the box
```

Port attachment:

- IPv4: `10.0.0.2:22` or `mypc:22`
- IPv6: `[2001:db8::2]:22` or `mypc6:22` (alias carries the port)
- Bare IPv6 without port: `2001:db8::2`

### 4.5 `routes`

```
routes {
    default  via 203.0.113.1 dev wan
    default6 via 2001:db8:1::1 dev wan
    10.9.0.0/16 via 10.0.10.254 metric 10
}
```

### 4.6 `defaults`

If omitted, unmatched packets drop. `* // *` sets reject. Per-family
`ipv4 drop` / `ipv6 reject` allowed.

### 4.7 `native`

```
native linux {
    # raw nftables appended to the gfw inet filter table, documented chain
}
native routeros {
    # raw RouterOS lines appended after gfw-owned rules
}
```

## 5. Worked dual-stack example

```
options {
    established yes
    forwarding  yes
    mgmt  192.0.2.0/24 -> local:22 tcp
}

interfaces {
    wan   eth0         203.0.113.2/24  2001:db8:1::2/64
    lan   eth1 vlan 10 10.0.10.1/24    2001:db8:10::1/64
    mgmt  eth2         192.0.2.1/24
}

aliases {
    mypc   10.0.10.20
    mypc6  2001:db8:10::20
}

routes {
    default  via 203.0.113.1
    default6 via 2001:db8:1::1
}

firewall {
    lan [.] > wan
    lan     > wan
    *       > local:22 tcp
    *       > [wan:443] mypc:443 tcp
    mypc6   > wan
}

defaults {
    * / *
}
```

## 6. Migration from the 18 fixtures in `test/samp/`

The 2020 files stay in tree as historical inputs. v2 goldens live under
`testdata/v2/` starting Branch 2. Summary of syntax changes:

| 2020 | v2 |
|------|----|
| IPv4 only | IPv4 and IPv6; IPv6+port needs `[...]` |
| `native { -A INPUT ... }` iptables | `native linux` / `native routeros`; iptables rejected |
| `\| -m cpu --cpu 0` raw match | not portable; drop or move into `native linux` |
| no routes / VLANs | `routes`, `vlan N` |
| `@include ex_included.config` | `@include "ex_included.gfw"` (STRING required) |
| section splitter only | full parse + IR |
| `POLICIES` in original Mignis | already `defaults` in 2020; kept |

Per-file notes:

| Fixture | 2020 intent | v2 migration |
|---------|-------------|--------------|
| `ex_1.gfw` | wan/lan, lists, NAT, reject, native iptables, `|` formula | Rewrite addresses if needed; split `mypc <> wan`; replace `native` iptables; drop `| -m cpu` or move to `native linux`; `defaults { * / }` |
| `ex_2_1.gfw` | three ifaces, nested alias lists, DNAT, defaults to lan | Same NAT/list rewrite; `pclist1 (johnpc, harrypc, pclist2)` still valid; native iptables out |
| `ex_simple.gfw` | classic Mignis home router, `ignore`, masquerade, DNAT | Keep structure; `dummy eth2 none ignore` still valid; native out |
| `ex_simple_phi.gfw` | subset of simple | Same as simple |
| `ex_ctf.gfw` | CTF zones, proto list `(icmp, udp)`, `<>` | Proto lists remain; add IPv6 only if the lab needs it |
| `ex_ctf_expanded.gfw` | expanded `<>` into two `>` | Still valid; checker may note equivalence with `<>` |
| `ex_custom_aliases.gfw` | native uses alias names `lan`/`mypc` inside iptables | Those native lines are **not** v2; rewrite as firewall rules or `native linux` nft |
| `ex_include.gfw` | `@include ex_included.config` | `@include "ex_included.gfw"`; included file must be v2 sections |
| `ex_included.gfw` | interfaces+aliases fragment | Becomes a proper include fragment (no requirement to be a full policy) |
| `ex_interfaces_addr_overlap.gfw` | lan and vpn same prefix | Still an **error** (R-SEM-08) |
| `ex_lists.gfw` | host lists, port lists, proto lists | Valid after optional dual-stack additions; syntax unchanged for IPv4 |
| `ex_local.gfw` | local INPUT/OUTPUT, SNAT/DNAT, `<>` | Valid; `| -m cpu` removed; `local [10.0.2.5:90] > mypc` remains SNAT+port form |
| `ex_sequences.gfw` | `{ }` sequences | Valid; still non-nested |
| `ex_tports.gfw` | ports, ranges, lists; comments asking about `wan:(88)` | `:(88)` remains accepted as a one-element list; nested lists still rejected |
| `ex_warning_dnat.gfw` | DNAT that may never match; raw state match | R-SEM-09 warning; `\| -m state --state NEW` is not v2 (established is default) |
| `ex_warning_overlap.gfw` | `lan > ext:80-90 udp` then `lan > *` | Shadow/overlap **warning** (R-SEM-07); `--strict` makes it an error |
| `n1.gfw` | native-only iptables fragment | Reject as a policy; not a v2 compilation unit |
| `n2.gfw` | empty native | Reject as incomplete policy (no interfaces/firewall); empty native alone is not enough |

`gfw learn migrate` (Branch 2) prints this table in text and JSON.

## 7. Compatibility stance

There is no `--syntax=2020` parser (R-DSL-20). Diagnostics on a 2020
file should mention the replacement when the failure is a known
migration (untagged `native`, iptables `-A`, bare `@include` path
without quotes).

## 8. Revision log

- **v1** (2026-12-26) — Branch 1. EBNF is the contract for Branch 2;
  minor token-name cleanups that do not change accepted language may
  land with a revision-log entry. Language changes need Larry's sign-off
  and, if they reverse ADR-0002, a new ADR.

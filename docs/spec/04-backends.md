# S-04 — Backends: Linux and MikroTik RouterOS v7

Satisfies: R-TGT-01..16, R-SEM-05, R-SEM-14, R-SEM-15  
Decisions: ADR-0003

Diagram: [03-ir-and-lowering.puml](diagrams/03-ir-and-lowering.puml)

## 1. Lowering strategy

Both backends:

1. Reject IR features marked `no` in the matrix (`E-TGT-UNSUP`).
2. Emit a header: `# gfw <version> target=<t> sha256=<policy>`.
3. Emit L2/L3 (interfaces, VLANs, addresses, forwarding, routes).
4. Emit address sets / address-lists from aliases that rules use.
5. Emit NAT, then filter, with **deny before allow**.
6. Emit defaults (drop or reject).
7. Append target-tagged native lines.

Linux compile output is a directory or a multi-document stream:

- `gfw.nft` — nftables
- `gfw.ip` — `ip` batch (`ip -batch`)
- `gfw.sysctl` — forwarding sysctls
- `gfw.tc` — only if qos lowered

RouterOS compile output is a single `gfw.rsc`.

## 2. Linux table / chain design

Prefer:

```
table inet gfw_filter {
  chain input    { type filter hook input priority 0; policy drop; }
  chain output   { type filter hook output priority 0; policy drop; }
  chain forward  { type filter hook forward priority 0; policy drop; }
}
table ip gfw_nat { ... prerouting / postrouting ... }
table ip6 gfw_nat { ... only if IPv6 NAT is in the matrix as yes/partial ... }
```

Owned tables are named `gfw_*`. Apply file starts with:

```
destroy table inet gfw_filter
destroy table ip gfw_nat
# then recreate
```

`nft -f gfw.nft` is one transaction: failure leaves the previous
ruleset (R-TGT-03). If `destroy table` is unavailable on an ancient
nft, Branch 3 documents the minimum nft version (expect nft 0.9+ /
current Debian/Ubuntu).

Conntrack: if `established yes`, each filter chain starts with
`ct state established,related accept` and `ct state invalid drop`.
When default rules are on, both backends also accept IPv6 Neighbor
Discovery (RS/RA/NS/NA) so DAD and on-link forwarding work under a
default-drop input policy.

Interface binding: `iifname` / `oifname` using the **device** (and VLAN
subif name, e.g. `eth1.10`), not only address sets — addresses alone
are spoofable. Connected prefixes still populate sets for alias matches.

Masquerade: `oifname wan masquerade` in `ip gfw_nat postrouting`.
IPv6 masquerade only if the matrix says yes for that kernel feature;
otherwise `E-TGT-UNSUP` or documented partial.

`ip -batch` applies link and IPv4 lines from `gfw.ip`. IPv6 lines are
stored with a `-6` prefix; `ip -batch` rejects that prefix, so apply
strips it and runs `ip -6 -batch`. Those lines create VLAN links
(`ip link add link eth1 name eth1.10 type vlan id 10`), addresses, and
routes. Sysctl:

```
net.ipv4.ip_forward=1
net.ipv6.conf.all.forwarding=1
```

when `forwarding yes`.

Rollback: keep `gfw.nft.prev` from `nft list table ...` before apply;
on failure after a partial `ip` batch, re-apply previous ip state
best-effort and restore nft from `.prev`. Spec the exact script in
Branch 3; this is the required behavior.

## 3. MikroTik RouterOS v7 design

`.rsc` structure:

```
# gfw ...
/interface vlan ...
/ip address ...
/ipv6 address ...
/ip firewall address-list ...
/ipv6 firewall address-list ...
/ip firewall nat ...
/ipv6 firewall nat ...
/ip firewall filter ...
/ipv6 firewall filter ...
/ip route ...
/ipv6 route ...
```

Idempotence (R-TGT-06):

1. Remove existing items whose comment starts with `gfw:`.
2. Add the new gfw-owned items with `comment=gfw:<id>`.

Filter order: drop/reject `gfw:` rules first, then accepts, then a
final `gfw:default` drop/reject. Do not reorder non-gfw rules the
operator added, except that gfw default drop is placed at the end of
the gfw-owned block.

RouterOS `forward` / `input` / `output` chains map like Linux.

IPv6 uses `/ipv6 firewall filter` and `/ipv6 firewall address-list`.
NAT66/NPTv6 follow the matrix.

Apply is `/import file=gfw.rsc` on the device (CHR harness). The
compiler does not call the API (R-TGT-15).

## 4. Atomic apply / rollback

| Target | Atomic unit | Rollback |
|--------|-------------|----------|
| Linux nft | `nft -f` transaction | previous ruleset remains if `nft -f` fails |
| Linux ip/sysctl | best-effort batch | restore saved `ip` state; documented as weaker than nft |
| RouterOS | `/import` is **not** fully atomic | harness exports before import; on failure re-import previous export. Document residual risk. |

## 5. Feature matrix

`yes` = v1 lowering required. `partial` = compile with documented
limits. `no` = `E-TGT-UNSUP` if the policy uses it. `later` = reserved;
checker warns `W-TGT-LATER`.

| IR feature | Linux nft+ip | RouterOS v7 |
|------------|--------------|-------------|
| IPv4 filter allow/drop/reject | yes | yes |
| IPv6 filter allow/drop/reject | yes | yes |
| Two-way `<>` | yes | yes |
| Established/related default | yes | yes |
| IPv4 masquerade | yes | yes |
| IPv4 SNAT to address | yes | yes |
| IPv4 DNAT / port forward | yes | yes |
| IPv6 NAT / NPTv6 | partial (kernel/nft dependent; default **no** until Branch 3 proves) | partial (v7 NPTv6; enable only after CHR proof) |
| Address lists / sets | yes (nft sets) | yes (address-list) |
| Port ranges and lists | yes | yes |
| icmp / icmpv6 | yes | yes |
| Interfaces + addresses | yes | yes |
| VLANs | yes | yes |
| Static routes v4/v6 | yes | yes |
| Default route | yes | yes |
| Forwarding sysctl / ROS ip settings | yes | yes |
| Logging option | yes (`log prefix gfw`) | yes (`log=yes`) |
| `ignore` interface | yes | yes |
| Management lockout (compile-time) | yes (IR check, both) | yes |
| `native` escape hatch | yes | yes |
| `qos` / `tc` / queues | later | later |
| Dynamic routing (OSPF/BGP) | no | no |
| iptables native | no | no |
| RouterOS API apply | n/a | no (v1) |

Branch 3 must not mark IPv6 NAT `yes` without a golden plus, in Branch
4, a packet test.

## 6. Syntax-check without VMs

- Linux: `nft -c -f gfw.nft` when `nft` exists; `ip -batch` dry
  review is structural (in-tree).
- RouterOS: in-tree `.rsc` checker (balanced commands, `gfw:` comments,
  both `/ip` and `/ipv6` when the policy is dual-stack). Full syntax
  is CHR import in Branch 4.

## 7. Revision log

- **v1** (2026-12-26) — Branch 1.
- **v1.1** (2026-12-26) — Branch 4: apply splits `gfw.ip` so IPv6 uses `ip -6 -batch`.

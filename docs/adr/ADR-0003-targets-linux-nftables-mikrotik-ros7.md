# ADR-0003 — Targets: Linux nftables+iproute2 and MikroTik RouterOS v7

Status: **Accepted** · Date: 2026-12-26 · Satisfies: R-OV-02, R-TGT-01..16

## Context

Original Mignis and 2020 gfw aimed at iptables. Larry settled current
targets:

1. **Linux native firewall/router:** nftables (`nft -f` atomic rulesets) +
   iproute2 (`ip`, `tc`, sysctl as needed).
2. **MikroTik RouterOS v7:** `.rsc` scripts for `/ip` and `/ipv6` firewall
   filter, NAT, address-lists, interfaces/VLANs, and routes.

The product is a **router and a firewall** on both targets, dual-stack.

iptables is legacy on current Linux. RouterOS v6 is out of scope.

## Decision

1. **Two backends, one IR.** `internal/backend/linux` and
   `internal/backend/mikrotik` lower the same IR. No target-specific
   policy language.
2. **Linux filter/NAT:** nftables. Apply unit is `nft -f` of a file that
   replaces gfw-owned tables atomically (`destroy table` + recreate
   inside one `nft -f` transaction, or `nft -f` with a single table
   replace as spec 04 specifies).
3. **Linux L3:** `ip` for links, addresses, VLANs, routes; sysctl for
   forwarding. `tc` when `qos` is implemented (feature matrix).
4. **No iptables backend.** 2020 `native { -A INPUT ... }` does not
   compile as v2.
5. **RouterOS:** emit `.rsc` text. Objects owned by gfw carry comment
   `gfw:<id>`. Import replaces the gfw-owned set. v1 does not use the
   RouterOS API or SSH as a compiler output path; operators import the
   script. The QEMU CHR harness may SCP+`/import`.
6. **Feature matrix is mandatory.** If a target cannot express an IR
   feature, compile fails or warns per spec 04 — never silently omits.
7. **IPv6 on both targets** for filter, addressing, and routing. IPv6 NAT
   follows each platform's real capability (matrix).

## Consequences

- Golden tests compare nft scripts and `.rsc` text.
- Host syntax check: `nft -c -f` when available; in-tree `.rsc` structural
  check; full proof in CHR/Linux QEMU (ADR-0005).
- Operators on Linux need `nftables` and `iproute2` on the box that
  applies; the compiler host only needs Go.
- `github.com/google/nftables` is not required for v1 (ADR-0001).

## Alternatives rejected

- **iptables-nft / iptables-legacy:** Larry settled nftables.
- **RouterOS v6:** Larry settled v7.
- **One target first, the other "later" with a different IR:** would
  freeze Linux-shaped IR; both targets are in scope from Branch 3.

## Revision log

- **2026-12-26** — accepted with Branch 1.

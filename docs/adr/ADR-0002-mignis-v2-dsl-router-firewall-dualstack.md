# ADR-0002 — Mignis v2 DSL: router + firewall, dual-stack

Status: **Accepted** · Date: 2026-12-26 · Satisfies: R-OV-01, R-DSL-01..20, R-SEM-01..18

## Context

Mignis (Focardi & Luccio, CSF 2014; `secgroup/Mignis`) showed that a small
declarative firewall language can be compiled to iptables with semantics
that do not depend on rule order: deny rules have priority; NAT is explicit;
established flows pass unless dropped.

Larry's 2020 `gfw` repo started a Go lexer and rewrote Mignis samples into
`.gfw` sections (`options`, `interfaces`, `aliases`, `firewall`, `defaults`,
`native`) plus lists, port ranges, sequences, and `@include`. The parser
was never finished. Those 18 fixtures are IPv4-only, iptables-oriented, and
firewall-only (no routing, no VLANs, no IPv6).

Larry settled: base on Mignis; freedom to deviate for simplicity and modern
techniques; document what changed from the 18 fixtures; combined **router
and firewall**; full **IPv4 and IPv6**.

IPv6 forces a syntax break: 2020 used `:port`, which collides with IPv6
colons. The 2020 lexer only recognizes dotted IPv4.

## Decision

1. **Keep Mignis core semantics.** Operators `>` `<>` `/` `//`. Deny
   (`/` `//`) wins over allow/NAT. Allow/NAT order does not matter.
   Established/related accepted by default. Unmatched packets follow
   `defaults` (default drop).
2. **Keep Mignis NAT sugar.** `[.]` masquerade; `[addr]` SNAT/DNAT;
   `[addr:port]` / `[addr port]` DNAT with port.
3. **Modernize the surface as gfw v2:**
   - Dual-stack addresses and prefixes; IPv6+port uses brackets.
   - `interfaces` may declare VLAN id and multiple prefixes.
   - New `routes` section (static routing).
   - Reserved `qos` section for later `tc` / RouterOS queues.
   - Target-tagged `native linux` / `native routeros`.
   - Optional `options { mgmt ... }` for the lockout guard.
   - Family keywords `icmpv6` / `ipv6-icmp`.
4. **No silent 2020 compatibility mode.** Each `test/samp/*.gfw` file is
   migrated in spec 02. `gfw learn migrate` explains rewrites.
5. **Router + firewall in one policy.** Forwarding, connected prefixes,
   and static routes are in-language, not an out-of-band `ip` script.
6. **IPv4 and IPv6 are equal.** A policy may be v4-only, v6-only, or dual.
   Mixing families in one match is an error.

## Consequences

- Agents and humans learn one language for both targets.
- 2020 fixtures are historical inputs for migration tests, not the v2
  golden parse set. Branch 2 adds `testdata/v2/` migrated policies.
- The 2020 lexer cannot be stretched to IPv6; Branch 2 writes
  `internal/syntax`.
- Order-independence is a semantic property the checker and explain
  engine must honor; backends may emit ordered nft/ROS rules that
  implement that property (deny chains first, then NAT, then allows).

## Alternatives rejected

- **Keep 2020 syntax unchanged:** cannot express IPv6 ports, routes, or
  VLANs cleanly; `native` is iptables-only.
- **First-match ordered rules (like raw nft):** throws away Mignis's
  main usability claim.
- **Separate v4 and v6 policy files:** contradicts dual-stack as one
  policy.

## Revision log

- **2026-12-26** — accepted with Branch 1.

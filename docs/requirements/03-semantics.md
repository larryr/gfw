# R-03 — Semantics, validation, and safety

Status: **Draft v1** · Decision: ADR-0002, ADR-0004

## Requirements

| ID | Requirement |
|----|-------------|
| R-SEM-01 | After parse, gfw SHALL resolve names (interfaces, aliases, `local`, `*`) and produce a target-independent IR. |
| R-SEM-02 | Address-family mixing in a single match (IPv4 source with IPv6 dest, or ICMPv6 on an IPv4-only rule) SHALL be an error. |
| R-SEM-03 | CIDR prefixes SHALL be canonicalizable; host bits set in a prefix (`10.0.0.1/24`) SHALL warn and may be accepted with the masked network, or rejected under `--strict`. Default: warn + mask. |
| R-SEM-04 | Ports SHALL be 1–65535; ranges low≤high; lists flatten; nested alias cycles are errors. |
| R-SEM-05 | Rule evaluation SHALL follow Mignis: order of allow/NAT statements does not matter; any matching drop/reject has priority; established/related return traffic is allowed unless explicitly dropped; unmatched packets take `defaults` (default drop). |
| R-SEM-06 | DNAT/SNAT SHALL be modeled on original packet headers vs translated headers as in the CSF 2014 semantics, extended to IPv6 NPTv6/NAT66 where the target supports it (see feature matrix). |
| R-SEM-07 | The checker SHALL detect shadowed rules (a later-irrelevant allow completely covered by an earlier deny or by a broader allow), overlapping rules with different actions, and contradictory NAT. |
| R-SEM-08 | Interface prefix overlap (two interfaces claiming the same connected prefix) SHALL be an error, matching the intent of `ex_interfaces_addr_overlap.gfw`. |
| R-SEM-09 | DNAT whose public match can never hit (wrong interface prefix, as in `ex_warning_dnat.gfw`) SHALL warn or error under `--strict`. |
| R-SEM-10 | A **management lockout guard** SHALL run when `options { mgmt ... }` declares the management source, destination (`local` or an address), protocol, and port. If the compiled policy would drop that flow, `check` fails. |
| R-SEM-11 | `gfw explain` SHALL answer a 5-tuple (plus optional iif/oif and conntrack state) with the verdict, matching rule ids, NAT translations, and route decision — same algorithm for humans and agents. |
| R-SEM-12 | Unused aliases and unreferenced interfaces SHALL warn. |
| R-SEM-13 | `local` means the router/firewall itself (INPUT/OUTPUT), distinct from forwarded traffic. |
| R-SEM-14 | Forwarding between interfaces requires IP forwarding enabled in the lowered config (`net.ipv4.ip_forward`, `net.ipv6.conf.all.forwarding`, RouterOS equivalent). |
| R-SEM-15 | Dual-stack policies SHALL compile independent IPv4 and IPv6 pipelines that share interface and alias names where the alias is family-specific or dual. |
| R-SEM-16 | Diagnostics SHALL have stable codes (`E-SEM-*`, `W-SEM-*`) and optional JSON via `--json`. |
| R-SEM-17 | `--strict` SHALL turn selected warnings (shadow, overlap, host-bits, unused) into errors. |
| R-SEM-18 | The IR SHALL be dumpable (`gfw compile --emit=ir`) for tests and agent inspection. |

## Open questions

- OQ-SEM-1: Is established/related on by default? *Stance: yes, matching
  Mignis and 2020 `established yes`; `options { established no }` disables.*
- OQ-SEM-2: Does `<>` install reverse established only, or a full reverse
  allow? *Stance: Mignis two-way forward — new connections allowed both
  ways.*

## Revision log

- **v1** (2026-12-26) — initial.

# R-02 — DSL requirements

Status: **Draft v1** · Decision: ADR-0002

## Requirements

| ID | Requirement |
|----|-------------|
| R-DSL-01 | The source language SHALL be a text DSL in `.gfw` files, derived from Mignis and the 2020 gfw fixtures, modernized as gfw v2. |
| R-DSL-02 | A policy SHALL be organized in named sections. Required conceptual sections: `options`, `interfaces`, `aliases`, `firewall`. Additional v2 sections: `routes`, `qos` (reserved), `defaults`, `native`. |
| R-DSL-03 | Section order in the file SHALL NOT change meaning, except that `@include` is processed at the point of inclusion before semantic analysis. Duplicate sections of the same kind are an error. |
| R-DSL-04 | The language SHALL support IPv4 and IPv6 addresses, prefixes, and ranges as first-class values. IPv6 with a port SHALL use bracket form (`[2001:db8::1]:443`). |
| R-DSL-05 | Interface declarations SHALL bind a policy name to a device (Linux ifname or RouterOS interface name), optional VLAN id, and one or more prefixes (dual-stack allowed). |
| R-DSL-06 | Aliases SHALL name hosts, prefixes, ranges, nested lists, and (v2) address-sets used by both filter and routing. |
| R-DSL-07 | Firewall statements SHALL keep Mignis operators: `>` allow one-way, `<>` allow two-way, `/` drop, `//` reject. |
| R-DSL-08 | NAT SHALL keep Mignis forms: source NAT / masquerade `[.]` or `[addr]`, destination NAT `[addr]` or `[addr:port]`. |
| R-DSL-09 | Match extras SHALL include protocol (`tcp`, `udp`, `icmp`, `icmpv6`, `ipv6-icmp` alias), ports, port ranges, and port lists. Target-specific raw match text from 2020 (`\| -m cpu ...`) is NOT portable v2 syntax; see R-DSL-16. |
| R-DSL-10 | `@include "path"` SHALL splice another policy fragment. Include cycles are an error. Paths are relative to the including file. |
| R-DSL-11 | Comments SHALL be `#` to end of line. Blank lines are ignored. |
| R-DSL-12 | Lists `(a, b, c)` and sequences `{ ... }` (non-nested) from the 2020 fixtures SHALL remain, with the same grouping meaning. |
| R-DSL-13 | The `routes` section SHALL declare static routes: destination prefix, next-hop or interface, optional metric, IPv4 and IPv6. |
| R-DSL-14 | `defaults` SHALL declare the unmatched-packet action per hook or globally (`drop` default, `reject` optional), independently per address family if specified. |
| R-DSL-15 | Identifiers SHALL match `[A-Za-z_][A-Za-z0-9_]*`. Reserved words are listed in spec 02. |
| R-DSL-16 | `native` blocks SHALL be target-tagged (`native linux`, `native routeros`) and are escape hatches. Untagged `native { iptables }` from 2020 fixtures is a migration item, not v2. |
| R-DSL-17 | The grammar SHALL be specified as EBNF in spec 02 and served by `gfw learn grammar`. |
| R-DSL-18 | Every 2020 fixture in `test/samp/*.gfw` SHALL have a documented migration: accepted with a rewrite, accepted as compatibility syntax, or rejected with a diagnostic that names the replacement. |
| R-DSL-19 | The lexer/parser SHALL report diagnostics with file, line, column, and a stable code (`E-SYN-*`, `E-LEX-*`). |
| R-DSL-20 | Compatibility: a dedicated `--syntax=2020` mode is NOT required. Migration is a documented rewrite, optionally assisted by `gfw learn migrate`. |

## Open questions

- OQ-DSL-1: Keep 2020 `defaults` / `POLICIES` naming? *Stance: v2 uses
  `defaults` as in the 2020 fixtures (the original Mignis `POLICIES` was
  already renamed).*
- OQ-DSL-2: Allow unbracketed IPv6 without ports? *Stance: yes
  (`2001:db8::1`); ports require brackets.*

## Revision log

- **v1** (2026-12-26) — initial.

# R-05 — Targets: Linux and MikroTik RouterOS v7

Status: **Draft v1** · Decision: ADR-0003

## Requirements

| ID | Requirement |
|----|-------------|
| R-TGT-01 | Linux lowering SHALL emit an nftables ruleset suitable for `nft -f` atomic replace of the gfw-owned tables. |
| R-TGT-02 | Linux lowering SHALL emit `iproute2` configuration for addresses, links/VLANs, and routes (`ip`), plus sysctl for forwarding. `tc` is used when `qos` is present and the feature matrix says so. |
| R-TGT-03 | Linux apply SHALL be atomic at the nftables layer: a failed `nft -f` leaves the previous gfw tables in place. Route/address apply SHALL be planned and rolled back on failure where the kernel allows. |
| R-TGT-04 | Linux IPv4 and IPv6 SHALL use `inet` and/or `ip`+`ip6` tables as specified in spec 04; dual-stack policies MUST install both families. |
| R-TGT-05 | MikroTik lowering SHALL emit RouterOS v7 `.rsc` covering `/ip` and `/ipv6` firewall filter, NAT, address-list, interface/VLAN, and route. |
| R-TGT-06 | RouterOS scripts SHALL be idempotent on re-import: gfw-owned objects are tagged with a comment prefix `gfw:` and replaced as a set. |
| R-TGT-07 | Both backends SHALL consume the same IR; target-specific gaps SHALL be reported at compile time, not silently dropped. |
| R-TGT-08 | A feature matrix in spec 04 SHALL list every IR feature × target as `yes`, `partial`, or `no`, with the lowering note. |
| R-TGT-09 | Masquerade, SNAT, DNAT, and redirect SHALL lower on both targets for IPv4. IPv6 NAT/NPTv6 SHALL follow the feature matrix (RouterOS v7 and nftables capabilities differ). |
| R-TGT-10 | VLAN interfaces declared in the policy SHALL be created or referenced on both targets. |
| R-TGT-11 | Static routes from the `routes` section SHALL lower to `ip route` / `ip -6 route` and RouterOS `/ip route` / `/ipv6 route`. |
| R-TGT-12 | Default drop (or explicit defaults) SHALL be the last filter action on both targets. |
| R-TGT-13 | `native linux` / `native routeros` fragments SHALL be appended in a documented place and syntax-checked only as opaque text plus target tool availability. |
| R-TGT-14 | Compile output SHALL include a header comment with policy hash, gfw version, and target. |
| R-TGT-15 | `gfw apply --target linux` MAY invoke `nft` and `ip` when those tools exist; otherwise compile-to-file is the supported path. RouterOS apply is out-of-band (upload/import `.rsc`); the compiler does not speak the RouterOS API in v1. |
| R-TGT-16 | Syntax-check: Linux artifacts SHOULD be checkable with `nft -c -f` when `nft` is installed. RouterOS artifacts are checked by the CHR harness in Branch 4; host-side, a structural `.rsc` checker lives in-tree. |

## Open questions

- OQ-TGT-1: nftables `inet` family vs split `ip`/`ip6`? *Stance: prefer
  `table inet gfw` for filter where rules are family-agnostic; NAT and
  some IPv6 specifics may use `ip`/`ip6` tables. Spec 04 decides the
  exact table set.*

## Revision log

- **v1** (2026-12-26) — initial.

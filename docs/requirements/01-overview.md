# R-01 — Overview, vision, and ID scheme

Status: **Draft v1** (Branch 1)

## 1. What gfw is

**gfw** compiles a declarative network policy into a combined **router and
firewall** configuration. One policy describes interfaces (including VLANs),
addresses, routes, filter rules, and NAT for **IPv4 and IPv6**. The compiler
lowers that policy to:

- Linux: `nftables` + `iproute2` (`ip`, `tc`) + sysctl
- MikroTik RouterOS v7: `.rsc` scripts

The DSL is derived from **Mignis** (Ca' Foscari / CSF 2014) and from Larry's
2020 `gfw` lexer work. v2 modernizes that syntax; migration notes live in
[spec 02](../spec/02-dsl-grammar.md).

## 2. Vision

> An operator or an AI agent writes one `.gfw` policy, asks the same `gfw`
> binary to check, explain, and compile it, and applies the result on Linux
> or RouterOS v7 with packet-level proof in a QEMU lab. The binary itself
> teaches the grammar, idioms, examples, and target capabilities — no
> separate manual is required to get started.

## 3. Top-level requirements

| ID | Requirement |
|----|-------------|
| R-OV-01 | gfw SHALL compile one policy into a combined router+firewall configuration for IPv4 and IPv6. |
| R-OV-02 | gfw SHALL target Linux nftables+iproute2 and MikroTik RouterOS v7 (ADR-0003). |
| R-OV-03 | gfw SHALL be written in latest stable Go, stdlib-first (ADR-0001). |
| R-OV-04 | Humans and AI agents SHALL use the same CLI verification, validation, explain, and learn surface (ADR-0004). |
| R-OV-05 | Packet-level claims SHALL be verifiable in QEMU VMs for both targets (ADR-0005). |
| R-OV-06 | Requirement IDs are stable. Never renumber; deprecate in place. Specs cite the IDs they satisfy. |

The OV IDs above are the only overview IDs. Domain IDs use the prefixes
`R-DSL`, `R-SEM`, `R-CLI`, `R-TGT`, `R-VM` as specified for this project.

## 4. Glossary

| Term | Meaning |
|------|---------|
| **Mignis** | Declarative firewall language; order-independent rules; deny-priority; operators `>` `<>` `/` `//`; NAT `[.]` and `[addr]`. |
| **gfw v2** | This project's modernized DSL (ADR-0002). |
| **Policy** | One compilation unit: a `.gfw` file plus `@include`d files. |
| **IR** | Target-independent intermediate representation after semantic analysis. |
| **Lowering** | IR → Linux nft/ip/tc/sysctl or RouterOS `.rsc`. |
| **Deny-priority** | A matching `/` or `//` wins over any matching allow/NAT rule (Mignis). |
| **Lockout guard** | Check that the compiled policy still permits the declared management path. |
| **CHR** | MikroTik Cloud Hosted Router, used as the RouterOS v7 QEMU guest. |
| **Learn** | `gfw learn` self-learning help embedded in the binary. |

## 5. Document map

- [02-dsl.md](02-dsl.md) — `R-DSL-*`
- [03-semantics.md](03-semantics.md) — `R-SEM-*`
- [04-cli.md](04-cli.md) — `R-CLI-*`
- [05-targets.md](05-targets.md) — `R-TGT-*`
- [06-qemu.md](06-qemu.md) — `R-VM-*`

## 6. Open questions

- OQ-OV-1: Should `apply` to a live Linux host be in the `gfw` binary, or a
  separate helper? *Current stance: `gfw apply --target linux` may invoke
  `nft`/`ip` when run as root on the target; default workflow is compile to
  files, then apply. Recorded in spec 04.*
- OQ-OV-2: Is `tc` shaping required in v1 of the compiler, or reserved?
  *Current stance: grammar and IR reserve a `qos` section; Linux lowering of
  `tc` may land after basic filter/NAT/route. Spec 04 feature matrix marks
  it.*

## 7. Revision log

- **v1** (2026-12-26) — initial Branch 1 draft.

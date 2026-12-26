# gfw documentation

**gfw** compiles a Mignis-derived `.gfw` policy into a combined dual-stack
**router + firewall** configuration for Linux (`nftables` + `iproute2`) and
MikroTik RouterOS v7.

This tree is the Branch 1 design baseline. Implementation starts on the
next stacked branch (see [`agents/HANDOFF.md`](../agents/HANDOFF.md)).

## How this tree is organized

- **[requirements/](requirements/)** — *what and why*. Stable R-IDs
  (`R-DSL-05`, `R-SEM-10`, `R-CLI-03`, `R-TGT-01`, `R-VM-04`, …). Each
  file ends with open questions and a revision log.
- **[adr/](adr/)** — immutable decision records ADR-0001..0005.
- **[spec/](spec/)** — *how*. Numbered specs that cite R-IDs and ADRs.
- **[spec/diagrams/](spec/diagrams/)** — PlantUML sources. Never commit
  rendered images. Verify with `plantuml -checkonly docs/spec/diagrams/*.puml`.
- **[proposals/](proposals/)** — discussion drafts pending Larry's
  decision. v2 stays frozen until a follow-up ADR is approved.

## Proposals

| # | Document | One-liner |
|---|----------|-----------|
| 0001 | [proposals/0001-language-ergonomics-v2.1-v3.md](proposals/0001-language-ergonomics-v2.1-v3.md) | KISS language ergonomics: additive v2.1 vs breaking v3; operator evaluation |

## Reading order

| # | Document | One-liner |
|---|----------|-----------|
| 1 | [requirements/01-overview.md](requirements/01-overview.md) | Vision, glossary, ID scheme |
| 2 | [requirements/02-dsl.md](requirements/02-dsl.md) | Language requirements |
| 3 | [requirements/03-semantics.md](requirements/03-semantics.md) | IR, checks, explain, lockout |
| 4 | [requirements/04-cli.md](requirements/04-cli.md) | CLI, learn, JSON, exit codes |
| 5 | [requirements/05-targets.md](requirements/05-targets.md) | Linux and RouterOS v7 |
| 6 | [requirements/06-qemu.md](requirements/06-qemu.md) | VM verification |
| 7 | [adr/ADR-0001-go-and-dependencies.md](adr/ADR-0001-go-and-dependencies.md) | Latest Go, stdlib-first |
| 8 | [adr/ADR-0002-mignis-v2-dsl-router-firewall-dualstack.md](adr/ADR-0002-mignis-v2-dsl-router-firewall-dualstack.md) | DSL and semantics |
| 9 | [adr/ADR-0003-targets-linux-nftables-mikrotik-ros7.md](adr/ADR-0003-targets-linux-nftables-mikrotik-ros7.md) | Targets |
| 10 | [adr/ADR-0004-ai-agent-self-learning-cli-and-validation.md](adr/ADR-0004-ai-agent-self-learning-cli-and-validation.md) | CLI parity and learn |
| 11 | [adr/ADR-0005-qemu-vm-verification-harness.md](adr/ADR-0005-qemu-vm-verification-harness.md) | QEMU labs |
| 12 | [spec/01-architecture.md](spec/01-architecture.md) | Packages, boundaries, pipeline |
| 13 | [spec/02-dsl-grammar.md](spec/02-dsl-grammar.md) | EBNF, examples, 2020 migration |
| 14 | [spec/03-ir-and-semantics.md](spec/03-ir-and-semantics.md) | IR, checks, explain model |
| 15 | [spec/04-backends.md](spec/04-backends.md) | Lowering, apply, feature matrix |
| 16 | [spec/05-cli-and-agent-ux.md](spec/05-cli-and-agent-ux.md) | Commands, learn, JSON schemas |
| 17 | [spec/06-qemu-test-harness.md](spec/06-qemu-test-harness.md) | VM topology and runner |
| 18 | [spec/07-test-plan.md](spec/07-test-plan.md) | Test matrix mapped to R-IDs |

## Rendering the diagrams

```sh
plantuml -checkonly docs/spec/diagrams/*.puml
plantuml -tsvg docs/spec/diagrams/*.puml   # local preview only; do not commit SVG
```

## Conventions

- Requirement IDs are permanent; never renumber — deprecate instead (R-OV-06).
- Specs cite the R-IDs and ADRs they implement.
- ADRs are immutable once accepted; supersede with a new number.
- Proposals are drafts for discussion; v2 specs and goldens stay frozen.
- 2020 fixtures: `test/samp/*.gfw`. Mignis: `secgroup/Mignis`, CSF 2014.

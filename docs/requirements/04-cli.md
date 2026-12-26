# R-04 — CLI and AI-agent UX

Status: **Draft v1** · Decision: ADR-0004

## Requirements

| ID | Requirement |
|----|-------------|
| R-CLI-01 | The product SHALL ship one binary, `gfw`, with subcommands. No separate agent-only binary. |
| R-CLI-02 | Subcommands SHALL include at least: `check`, `compile`, `explain`, `learn`, `version`. `apply` is specified in R-TGT. |
| R-CLI-03 | `gfw learn` with no topic SHALL list topics. Topics SHALL include at least: `grammar`, `idioms`, `examples`, `targets`, `linux`, `routeros`, `diagnostics`, `schema`, `migrate`, `exit-codes`. |
| R-CLI-04 | Every `learn` topic SHALL be available as human-readable text (default) and as structured JSON (`--json`). |
| R-CLI-05 | `check`, `compile`, `explain`, and `learn` SHALL accept `--json` and emit documented schemas (R-CLI-04 / spec 05). |
| R-CLI-06 | Exit codes SHALL be stable: 0 success; 1 usage; 2 syntax/lex; 3 semantic/validation; 4 target lowering; 5 apply/runtime; 6 internal. Documented by `gfw learn exit-codes`. |
| R-CLI-07 | Human-readable diagnostics SHALL go to stderr; primary output (compiled config, explain verdict, learn body) SHALL go to stdout. JSON mode writes one JSON object to stdout. |
| R-CLI-08 | Verification and validation (`check`, `explain`, compile-time checks) SHALL be identical for a human at a TTY and an agent capturing pipes. No TTY-only hidden checks. |
| R-CLI-09 | `gfw check` SHALL run lex, parse, semantic analysis, and the safety checker (shadow, overlap, lockout) without writing target config. |
| R-CLI-10 | `gfw compile --target linux\|routeros` SHALL write target artifacts to `--out` or stdout. |
| R-CLI-11 | `gfw explain` SHALL take a policy and a packet description and print the IR-level trace (R-SEM-11). |
| R-CLI-12 | `gfw learn examples` SHALL include dual-stack, NAT, VLAN, routing, and lockout examples that `check` accepts. |
| R-CLI-13 | Help (`-h`, `help`, `learn`) SHALL NOT require network access. All learn content is embedded in the binary. |
| R-CLI-14 | The CLI SHALL be usable non-interactively: no prompts, no pager, no color unless `--color=auto\|always`. |
| R-CLI-15 | `gfw version` SHALL print compiler version, supported syntax version (`gfw-v2`), and supported targets. |

## Open questions

- OQ-CLI-1: Subcommand vs flag soup? *Stance: subcommands.*

## Revision log

- **v1** (2026-12-26) — initial.

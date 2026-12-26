# Session handoff — shared memory between agent sessions

Protocol: see `CLAUDE.md` §"Session handoff protocol". Read top-to-bottom;
newest session entry first. Keep this file on the feature branch with the
work; do not commit directly to `master`. Prune freely — git keeps history.

## In-flight claims (check before touching these areas)

- **Branch 2 (this work):** `cursor/go-core-compiler-27da`
  owns `internal/*`, `cmd/gfw`, `testdata/**`, `go.mod`, and retirement of
  the 2020 `gfw.go` / `lex/` / `parser/` / `cmd/gfwlex` tree.
  Stacked on Branch 1 (`cursor/docs-architecture-and-process-8464`).
- **Branch 1:** `cursor/docs-architecture-and-process-8464`
  owns docs/process. PR [#1](https://github.com/larryr/gfw/pull/1).
- **Open PRs:** #1 Branch 1. Branch 2 PR targets Branch 1's head.

## Current state (update in place)

- **Repo at Branch 2:** Go module `larryr/gfw`, `go 1.27`, toolchain
  **1.27.5**. Stdlib only; 2020 `golang.org/x/net` removed.
- **Implemented:** `internal/syntax` (lexer, parser, `@include`, AST),
  `internal/sema`, `internal/ir` (dump + Mignis eval), `internal/check`,
  `internal/explain`, `internal/learn` (embedded topics), `internal/diag`,
  `internal/backend` stub, `cmd/gfw` (`check`/`validate`, `compile`,
  `explain`/`trace`, `learn`, `version`, `ast`, `ir`).
- **Not in Branch 2:** Linux/RouterOS lowering (`compile --target` exits 4),
  `apply`, QEMU harness.
- **2020 fixtures** remain in `test/samp/` as migration inputs. v2 goldens
  live in `testdata/v2/`. There is no `--syntax=2020` mode.
- **Settled with Larry (2026-12-26):** see Branch 1 notes below.

## Planned branch / PR roadmap

| Branch | Delivers | Depends on |
|--------|----------|------------|
| **1** architecture/docs/test-plan | Process, R-IDs, ADRs, specs, diagrams, test plan | — |
| **2** Go core compiler + self-learning CLI | `internal/syntax`, `sema`, `ir`, `check`, `explain`, `learn`, `diag`, `cmd/gfw`; unit + golden + fuzz | Branch 1 |
| **3** backends | `internal/backend/linux`, `internal/backend/mikrotik`; golden nft/rsc | Branch 2 |
| **4** QEMU VM harnesses | Linux guest + CHR v7; packet-level allow/deny | Branch 3 |

When stacking, Branch 2's base is Branch 1's head, not `master`.
Branch 3's base should be Branch 2's head until those PRs merge.

## Environment & account facts

- Default branch name is **`master`**, not `main`.
- Latest stable Go as of 2026-12-26: **1.27.5**. This Branch 2 session
  installed `/usr/local/go` (go1.27.5). The image default was go1.22.2.
- `gofmt -l .` empty; `go vet ./...` clean; `go test -race ./...` pass.
- Short fuzz smoke: `FuzzLex`, `FuzzParse`, `FuzzExplain` (5s each).
- PlantUML / QEMU: unchanged from Branch 1. QEMU still absent here.
- `gh` is read-only; create/update PRs with ManagePullRequest.

## Learnings / dead ends

- 2020 lexer cannot do IPv6; Branch 2 wrote a new `internal/syntax`.
- IPv6+port requires `[addr]:port`. Unbracketed valid IPv6 is a host.
- `[` after a firewall operator is DNAT unless the bracketed text is IPv6.
- Interface prefixes with host bits (`10.0.0.1/24`) warn `W-SEM-HOSTBITS`
  and are masked; original host addresses are kept for `local` matching.
- `lan > wan` matches forwarded traffic whose route egresses `wan`, not
  only destinations inside wan's connected prefix. Policies that allow
  internet egress need a default route (or `0.0.0.0/0` on the wan iface).
- Parser recovery must always consume a token; otherwise fuzz inputs can
  loop. Keep the `syncLine` progress guard.
- `go test ./...` fuzz *smoke* is seed-only; long fuzz belongs in an
  explicit `-fuzz=` run. Unbounded parallel fuzz OOMed this VM once.
- Do not stretch `internal/check` to import `explain`; lockout uses
  `ir.Eval` so package boundaries stay as spec 01.

## Session log

### 2026-12-26 — Branch 2 core compiler

Implemented the v2 pipeline through IR, checker, explain, and learn CLI.
Retired the 2020 splitter/lexer/parser. Next: Larry reviews; Branch 3
backends.

### 2026-12-26 — Branch 1 design scaffolding

Wrote CLAUDE.md, AGENTS.md, REVIEW-PROCESS, requirements, ADR-0001..0005,
specs 01–07, diagrams, test plan. Next was Branch 2 compiler.

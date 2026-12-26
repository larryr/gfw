# Session handoff — shared memory between agent sessions

Protocol: see `CLAUDE.md` §"Session handoff protocol". Read top-to-bottom;
newest session entry first. Keep this file on the feature branch with the
work; do not commit directly to `master`. Prune freely — git keeps history.

## In-flight claims (check before touching these areas)

- **Branch 1 (this work):** `cursor/docs-architecture-and-process-8464`
  owns `CLAUDE.md`, `AGENTS.md`, `agents/*`, `docs/**`, and a short
  `README.md` pointer. Docs, specs, diagrams, process, and test plan only.
  No Go implementation on this branch.
- **Open PRs:** [#1](https://github.com/larryr/gfw/pull/1) Branch 1
  (`cursor/docs-architecture-and-process-8464`). No other gfw PRs
  existed at start (`larryr/gfw` had zero PRs and zero issues).

## Current state (update in place)

- **Repo at Branch 1 start:** default branch `master` at `37124fc`
  ("start adding parser"). Apache-2.0. Partial 2020 Go: Pike-style lexer
  (`lex/`), empty parser stubs (`parser/`), section splitter (`gfw.go`),
  18 fixtures in `test/samp/*.gfw`, Vagrant Alpine stub in `tool/vmenv/`.
  `go.mod` still says `go 1.13`. Last push 2020-07-06.
- **Settled with Larry (2026-12-26):**
  - Base on Mignis; freedom to modernize 2020 `.gfw` syntax; document
    every change from the 18 fixtures.
  - Combined router **and** firewall; full IPv4 and IPv6.
  - Linux: nftables (`nft -f` atomic) + iproute2 (`ip`, `tc`, sysctl).
  - MikroTik: RouterOS v7 `.rsc` (`/ip` and `/ipv6` filter, NAT,
    address-lists, interfaces/VLANs, routes).
  - CLI with built-in self-learning help; identical verification for
    humans and AI agents; human-readable and JSON.
  - Latest Go; stdlib first, then `golang.org/x/...` when justified.
  - QEMU harnesses for Linux and MikroTik CHR v7.
  - Feature branches + PRs; do not commit to `master`.
- **This session (Branch 1):** wrote process scaffolding, requirements
  (stable R-IDs), ADR-0001..0005, specs 01–07, five PlantUML diagrams,
  and the test plan. Implementation is explicitly deferred.

## Planned branch / PR roadmap

| Branch | Delivers | Depends on |
|--------|----------|------------|
| **1** architecture/docs/test-plan | Process, R-IDs, ADRs, specs, diagrams, test plan | — |
| **2** Go core compiler + self-learning CLI | `internal/syntax`, `sema`, `ir`, `check`, `explain`, `learn`, `diag`, `cmd/gfw`; unit + golden + fuzz; `gfw check/compile --emit-ir/explain/learn` | Branch 1 merged |
| **3** backends | `internal/backend/linux`, `internal/backend/mikrotik`; golden nft/rsc; `nft -c` / ROS syntax checks where tools exist | Branch 2 |
| **4** QEMU VM harnesses | Linux guest + CHR v7; packet-level allow/deny IPv4+IPv6; apply/rollback | Branch 3 |

Do not start Branch 2 until Branch 1 is merged (or Larry says to stack).
When stacking, Branch 2's base is Branch 1's head, not `master`.

## Environment & account facts

- Default branch name is **`master`**, not `main`.
- Latest stable Go as of 2026-12-26: **1.27.5** (`go.dev/VERSION`).
  Cloud image that started this session had `go1.22.2` on PATH; Branch 2
  must install/pin current stable before compiling.
- PlantUML: `apt-get install -y plantuml` works; this session used
  PlantUML 1.2020.02. Verify with `plantuml -checkonly`.
- QEMU / `/dev/kvm` were **not** present on the Branch 1 cloud image.
  Branch 4 must confirm nested virt or fall back to TCG, and record the
  result here.
- MikroTik CHR images are vendor-distributed; the harness downloads a
  pinned CHR v7 image. Do not commit the image.

## Learnings / dead ends

- 2020 `lex/` only tokenizes IPv4 (`runIPH` is digits + `.`). IPv6 cannot
  be bolted on without a lexer rewrite — Branch 2 starts a new
  `internal/syntax` rather than stretching the 2020 lexer.
- 2020 port syntax (`:80`) collides with IPv6 colons. v2 requires
  brackets for IPv6-with-port (`[2001:db8::1]:80`) — see ADR-0002 and
  spec 02.
- Original Mignis is **order-independent** with deny-priority. Keep that
  in v2; do not silently switch to first-match ordered rules.
- `native { -A INPUT ... }` in 2020 fixtures is iptables-specific. v2
  native blocks are **target-tagged** (`native linux { ... }`,
  `native routeros { ... }`).
- `gh` is read-only in this cloud agent; create/update PRs with the
  ManagePullRequest tool, not `gh pr create`.

## Session log

### 2026-12-26 — Branch 1 design scaffolding

Wrote CLAUDE.md, AGENTS.md, REVIEW-PROCESS, requirements, ADR-0001..0005,
specs 01–07, diagrams, test plan. PlantUML `-checkonly` recorded in the
PR. Next: Larry reviews Branch 1; then Branch 2 compiler.

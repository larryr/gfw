# Session handoff — shared memory between agent sessions

Protocol: see `CLAUDE.md` §"Session handoff protocol". Read top-to-bottom;
newest session entry first. Keep this file on the feature branch with the
work; do not commit directly to `master`. Prune freely — git keeps history.

## In-flight claims (check before touching these areas)

- **Branch 3 (this work):** `cursor/linux-mikrotik-backends-608c`
  owns `internal/backend/**`, `cmd/gfw` compile/apply wiring,
  `testdata/backend/**`, `testdata/golden/linux/**`,
  `testdata/golden/mikrotik/**`, and learn target topics.
  Stacked on Branch 2 (`cursor/go-core-compiler-27da`).
- **Branch 2:** `cursor/go-core-compiler-27da` — PR
  [#2](https://github.com/larryr/gfw/pull/2), base Branch 1.
- **Branch 1:** `cursor/docs-architecture-and-process-8464`
  PR [#1](https://github.com/larryr/gfw/pull/1).

## Current state (update in place)

- **Repo at Branch 3:** Go module `larryr/gfw`, `go 1.27`, toolchain
  **1.27.5**. Stdlib only.
- **Implemented:** Branch 2 pipeline plus `internal/backend/linux`
  (nftables inet filter, ip NAT, `gfw.ip`/`gfw.sysctl`, apply/rollback
  wrappers) and `internal/backend/mikrotik` (idempotent `.rsc` with
  `gfw:` tags). `gfw compile --target linux|routeros|mikrotik` emits
  artifacts; `--json` uses `gfw.compile.v1`. `gfw apply --target linux`
  requires `nft` and `ip`.
- **IPv6 NAT:** feature matrix remains **no**. Dual-stack `lan [.] > wan`
  splits to an IPv6 masquerade rule and fails compile with `E-TGT-UNSUP`.
  Use an IPv4 source (`10.0.10.0/24 [.] > wan`) for dual-stack policies.
- **Not in Branch 3:** QEMU packet labs (Branch 4). `qos`/`tc` still later.
- **nft -c -f:** this VM has nftables 1.0.9. Unprivileged `nft -c` fails
  with netlink EPERM; tests retry `sudo nft -c -f`.
- **2020 fixtures** remain in `test/samp/`. v2 goldens: `testdata/v2/`.
  Backend goldens: `testdata/golden/linux` and `testdata/golden/mikrotik`.

## Planned branch / PR roadmap

| Branch | Delivers | Depends on |
|--------|----------|------------|
| **1** architecture/docs/test-plan | Process, R-IDs, ADRs, specs, diagrams, test plan | — |
| **2** Go core compiler + self-learning CLI | syntax/sema/ir/check/explain/learn/CLI | Branch 1 |
| **3** backends | linux nft+ip, mikrotik .rsc, golden/syntax tests | Branch 2 |
| **4** QEMU VM harnesses | Linux guest + CHR v7; packet-level allow/deny | Branch 3 |

Branch 3's base is Branch 2's head until those PRs merge.

## Environment & account facts

- Default branch name is **`master`**, not `main`.
- Latest stable Go as of 2026-12-26: **1.27.5** at `/usr/local/go`.
- `nft` lives in `/usr/sbin/nft`. `sudo nft -c -f` works here.
- `gh` is read-only; create/update PRs with ManagePullRequest.

## Learnings / dead ends

- `internal/backend` must not import `linux`/`mikrotik` (cycle). CLI Lookup
  wires the emitters.
- Dual-stack iface masquerade becomes a FamilyV6 NAT rule; matrix says no.
- Parser drops `#` lines in `native` blocks; passthrough tests need real
  target statements.
- Deny rules emit before allow, then established, then default — matches
  IR eval (deny beats established).
- Unprivileged `nft -c` cannot init netlink in this VM.

## Session log

### 2026-12-26 — Branch 3 backends

Linux nftables/iproute2 and RouterOS v7 emitters, CLI compile/apply,
golden + `nft -c -f` tests. Next: Larry reviews; Branch 4 QEMU.

### 2026-12-26 — Branch 2 core compiler

Implemented the v2 pipeline through IR, checker, explain, and learn CLI.

### 2026-12-26 — Branch 1 design scaffolding

Wrote CLAUDE.md, AGENTS.md, REVIEW-PROCESS, requirements, ADR-0001..0005,
specs 01–07, diagrams, test plan.

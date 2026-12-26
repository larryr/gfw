# Session handoff — shared memory between agent sessions

Protocol: see `CLAUDE.md` §"Session handoff protocol". Read top-to-bottom;
newest session entry first. Keep this file on the feature branch with the
work; do not commit directly to `master`. Prune freely — git keeps history.

## In-flight claims (check before touching these areas)

- **Branch 4 (this work):** `cursor/qemu-vm-test-harness-41f9`
  owns `internal/vm/**`, `test/vm/**`, `testdata/vm/**`, `scripts/vm-*`,
  and the apply/ND fixes those labs required.
  Stacked on Branch 3 (`cursor/linux-mikrotik-backends-608c`).
- **Branch 3:** `cursor/linux-mikrotik-backends-608c`
  owns `internal/backend/**`, `cmd/gfw` compile/apply wiring,
  backend goldens, and learn target topics.
- **Branch 2:** `cursor/go-core-compiler-27da` — PR
  [#2](https://github.com/larryr/gfw/pull/2), base Branch 1.
- **Branch 1:** `cursor/docs-architecture-and-process-8464`
  PR [#1](https://github.com/larryr/gfw/pull/1).

## Current state (update in place)

- **Repo at Branch 4:** Go module `larryr/gfw`, `go 1.27`, toolchain
  **1.27.5**. Stdlib only.
- **Implemented:** Branch 3 backends plus `internal/vm` QEMU/netns
  harness. `go test -tags=vm` (or `-tags=qemu`) runs P-01..P-10.
  Default `go test -race ./...` stays untagged and fast.
- **Images:** pinned in `testdata/vm/images.lock` (Ubuntu noble
  20261215, CHR 7.25.3). Cache: `.cache/vm/`. Never committed.
- **Apply fix:** `ip -batch` rejects a leading `-6`; apply now runs
  IPv4/link lines with `ip -batch` and IPv6 lines with `ip -6 -batch`.
- **IPv6 ND:** default-drop input broke Neighbor Discovery. Both
  backends now accept RS/RA/NS/NA when default rules are on.
- **IPv6 NAT:** feature matrix remains **no**.
- **This Grok Build VM (2026-12-26):** no `/dev/kvm`, no vmx/svm.
  QEMU 8.2.2 TCG works. Linux netns, Linux QEMU, and CHR 7.25.3 QEMU
  packet labs all ran live here. See the Branch 4 PR body for exact
  case results.

## Planned branch / PR roadmap

| Branch | Delivers | Depends on |
|--------|----------|------------|
| **1** architecture/docs/test-plan | Process, R-IDs, ADRs, specs, diagrams, test plan | — |
| **2** Go core compiler + self-learning CLI | syntax/sema/ir/check/explain/learn/CLI | Branch 1 |
| **3** backends | linux nft+ip, mikrotik .rsc, golden/syntax tests | Branch 2 |
| **4** QEMU VM harnesses | Linux guest + CHR v7; packet-level allow/deny | Branch 3 |

Branch 4's base is Branch 3's head until those PRs merge.

## Environment & account facts

- Default branch name is **`master`**, not `main`.
- Latest stable Go as of 2026-12-26: **1.27.5** at `/usr/local/go`.
- `nft` lives in `/usr/sbin/nft`. `sudo nft -c -f` works here.
- Nested KVM is absent in this agent VM; QEMU labs used TCG.
- `gh` is read-only; create/update PRs with ManagePullRequest.

## Learnings / dead ends

- `internal/backend` must not import `linux`/`mikrotik` (cycle). CLI Lookup
  wires the emitters.
- Dual-stack iface masquerade becomes a FamilyV6 NAT rule; matrix says no.
- `ip -batch` treats `-6` as an OBJECT name; use `ip -6 -batch`.
- Default-drop nft/ROS input blackholes IPv6 ND (link-local). Accept ND.
- `fs.protected_regular=2` blocks root writes to another user's `/tmp` file;
  probes log via stdout instead.
- IPv4 `host:port` contains `:`; do not use that to detect IPv6.
- CHR `/import` fails if the harness bootstrap mgmt address is untagged.
- RouterOS SSH has no `true` command; probe with `:put gfw-ok`.
- Unprivileged `nft -c` cannot init netlink in this VM.

## Session log

### 2026-12-26 — Branch 4 QEMU / netns harness

Implemented `internal/vm`, pinned images, Linux netns smoke, Linux QEMU,
and CHR v7 QEMU packet labs. Next: Larry reviews.

### 2026-12-26 — Branch 3 backends

Linux nftables/iproute2 and RouterOS v7 emitters, CLI compile/apply,
golden + `nft -c -f` tests.

### 2026-12-26 — Branch 2 core compiler

Implemented the v2 pipeline through IR, checker, explain, and learn CLI.

### 2026-12-26 — Branch 1 design scaffolding

Wrote CLAUDE.md, AGENTS.md, REVIEW-PROCESS, requirements, ADR-0001..0005,
specs 01–07, diagrams, test plan.

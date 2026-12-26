# Session handoff — shared memory between agent sessions

Protocol: see `CLAUDE.md` §"Session handoff protocol". Read top-to-bottom;
newest session entry first. Keep this file on the feature branch with the
work; do not commit directly to `master`. Prune freely — git keeps history.

## In-flight claims (check before touching these areas)

- **Branch 5 (this work):** `cursor/example-policies-multivm-51b9`
  owns `examples/**`, multi-VM scenario harness in `internal/vm`,
  and the explain/sema fixes those labs required.
  Stacked on Branch 4 (`cursor/qemu-vm-test-harness-41f9`).
- **Branch 4:** `cursor/qemu-vm-test-harness-41f9`
  owns `internal/vm/**`, `test/vm/**`, `testdata/vm/**`, `scripts/vm-*`.
- **Branch 3:** `cursor/linux-mikrotik-backends-608c`
- **Branch 2:** `cursor/go-core-compiler-27da` — PR #2
- **Branch 1:** `cursor/docs-architecture-and-process-8464` — PR #1

## Current state (update in place)

- **Repo at Branch 5:** Go module `larryr/gfw`, `go 1.27`, toolchain
  **1.27.5**. Stdlib only.
- **Examples:** `examples/01`..`04` plus CHR-named variants. All complete
  policies pass `gfw check --strict`, compile for linux and mikrotik,
  and `nft -c -f`. `go test ./examples` covers check/compile/explain/nft.
- **Multi-VM labs:** `go test -tags=vm` runs Scenario A (home Linux +
  CHR), B (HQ Linux + Branch CHR), C (on-prem Linux + cloud-edge Linux).
- **Images:** pinned in `testdata/vm/images.lock`. Cache: `.cache/vm/`.
- **This Grok Build VM (2026-12-26):** no `/dev/kvm`. QEMU 8.2.2 TCG.
  Scenario A/B/C all ran live here.

## Planned branch / PR roadmap

| Branch | Delivers | Depends on |
|--------|----------|------------|
| **1** architecture/docs/test-plan | Process, R-IDs, ADRs, specs | — |
| **2** Go core compiler + CLI | syntax/sema/ir/check/explain/learn | Branch 1 |
| **3** backends | linux nft+ip, mikrotik .rsc | Branch 2 |
| **4** QEMU VM harnesses | Linux guest + CHR v7 packet labs | Branch 3 |
| **5** examples + multi-VM scenarios | progressive policies, A/B/C labs | Branch 4 |

## Environment & account facts

- Default branch name is **`master`**, not `main`.
- Latest stable Go as of 2026-12-26: **1.27.5**.
- Nested KVM is absent in this agent VM; QEMU labs used TCG.
- `gh` is read-only; create/update PRs with ManagePullRequest.

## Learnings / dead ends

- Interface addresses (`10.0.10.1/24`) are host+prefixlen; do not warn
  `W-SEM-HOSTBITS` on interfaces or `--strict` rejects every real policy.
- Explain DNAT must translate to the internal dest host, not the public
  match address (`[wan:443]`).
- Masquerade rules are allows: `guest_net [.] > wan` opens every guest
  WAN port. Restrict masquerade to the intended guest services.
- A blanket reverse drop (`iot / lan`) matches reply packets and, with
  deny-before-established emission, breaks LAN-initiated IoT flows.
  Use default-drop for zone isolation.
- Linux apply over SLIRP dies after nft load when the policy only allows
  mgmt SSH. Scenario labs apply L3 over SLIRP and `nft -f` over mgmt.
- `ip -batch` treats `-6` as an OBJECT name; use `ip -6 -batch`.
- Default-drop nft/ROS input blackholes IPv6 ND. Accept ND.
- CHR `/import` fails if the harness bootstrap mgmt address is untagged.

## Session log

### 2026-12-26 — Branch 5 examples and multi-VM scenarios

Added progressive example policies and live multi-VM QEMU scenarios
A/B/C. Fixed interface host-bit warnings, DNAT explain translation,
and lab apply/SSH plus reverse-drop isolation issues found by packets.

### 2026-12-26 — Branch 4 QEMU / netns harness

Implemented `internal/vm`, pinned images, Linux netns, Linux QEMU,
and CHR v7 QEMU packet labs.

### 2026-12-26 — Branch 3 backends

Linux nftables/iproute2 and RouterOS v7 emitters, CLI compile/apply.

### 2026-12-26 — Branch 2 core compiler

Implemented the v2 pipeline through IR, checker, explain, and learn CLI.

### 2026-12-26 — Branch 1 design scaffolding

Wrote CLAUDE.md, AGENTS.md, REVIEW-PROCESS, requirements, ADR-0001..0005,
specs 01–07, diagrams, test plan.

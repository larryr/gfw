# gfw — agent guide

**gfw** is a policy-to-configuration compiler for a combined **router + firewall**,
with full **IPv4 and IPv6**. Source policies are written in a Mignis-derived DSL
(`.gfw`). The compiler emits:

1. **Linux**: atomic `nftables` rulesets (`nft -f`) plus `iproute2` (`ip`, `tc`) and
   sysctl as needed.
2. **MikroTik RouterOS v7**: `.rsc` scripts covering `/ip` and `/ipv6` firewall
   filter, NAT, address-lists, interfaces/VLANs, and routes.

Design docs live in [`docs/`](docs/README.md) — read `docs/README.md` for the map
and reading order.

**Session handoff: read [`agents/HANDOFF.md`](agents/HANDOFF.md) before starting
work, and maintain it per the protocol below.** It is the shared memory between
sessions on different machines.

## Source choices — binding guidelines

These decisions are settled and recorded; do not re-decide them silently.
**Changing one requires a new, numbered ADR that explicitly supersedes it, plus
user sign-off.** ADRs are immutable once accepted; a changed decision is never
rewritten in place. The new ADR states what it supersedes and why; the superseded
ADR gets a one-line Status update pointing at the new one
(`Status: Accepted · Superseded by ADR-00NN (topic) — see there`), without
touching its original Context/Decision/Consequences text.

1. **Language & dependencies** (ADR-0001): **latest stable Go**. Prefer the Go
   standard library. `golang.org/x/...` (and other widely used libraries from
   Google / the Go authors) only when a concrete need is not reasonably met by
   stdlib, recorded in the ADR or a superseding ADR. No third-party CLI
   frameworks, parser generators, or assertion libraries.
2. **DSL** (ADR-0002): Mignis-derived `.gfw` syntax, modernized as **gfw v2** for
   dual-stack router+firewall. Freedom to deviate from 2020 fixtures for
   simplicity; every change from `test/samp/*.gfw` is documented in
   `docs/spec/02-dsl-grammar.md`.
3. **Targets** (ADR-0003): Linux `nftables` + `iproute2` and MikroTik RouterOS v7
   only. Combined router and firewall. IPv4 and IPv6 are first-class and equal.
4. **CLI & validation** (ADR-0004): one binary, `gfw`. Humans and AI agents get
   the **same** check / compile / explain / learn surface. Self-learning help is
   built into the binary (`gfw learn`), with human-readable and JSON output.
5. **Verification** (ADR-0005): packet-level proof runs in reproducible QEMU VMs
   (Linux guest with nftables+iproute2; MikroTik CHR v7). Host-side golden and
   syntax checks are necessary but not sufficient for apply/forwarding claims.

## Go conventions

- Module path: `larryr/gfw`. `go.mod` `go` directive tracks the current stable
  major.minor (today: 1.27). Branch 2 bumps the 2020 `go 1.13` pin.
- Layout (planned; Branch 2+ implements):
  - `cmd/gfw` — CLI entry; thin. No business logic.
  - `internal/syntax` — lexer, parser, AST, source positions.
  - `internal/sema` — name resolution, types, CIDR/port checks, IR build.
  - `internal/ir` — target-independent intermediate representation.
  - `internal/check` — shadowing, overlap, conflict, lockout, unused names.
  - `internal/explain` — packet trace against IR (same model for humans and agents).
  - `internal/backend/linux` — nftables + iproute2 lowering and apply plan.
  - `internal/backend/mikrotik` — RouterOS v7 `.rsc` lowering.
  - `internal/learn` — embedded self-learning topics (grammar, idioms, examples,
    target capabilities).
  - `internal/diag` — diagnostics with stable codes, spans, JSON and text.
- `gofmt` / `go fmt` clean. `go vet` clean. Tests live next to the code
  (`*_test.go`). Golden files under `testdata/`.
- Errors: wrap with `%w`; diagnostics for user-facing policy errors go through
  `internal/diag`, never `log.Fatal` from libraries.
- No `init()` side effects that touch the network or filesystem beyond reading
  the policy the user named.
- Soft cap **~400 lines per file**; split along behavioral seams.
- Public API of `internal/` packages is the compiler pipeline, not a framework.
- CLI flags: stdlib `flag` (or a tiny in-tree dispatcher). Subcommands:
  `check`, `compile`, `explain`, `learn`, `apply` (apply is target-side / VM).
- JSON: `encoding/json`. Schemas are documented in `docs/spec/05-cli-and-agent-ux.md`
  and emitted by `gfw learn schema`.

## Documentation conventions

- Requirements carry stable IDs (`R-DSL-05`, `R-SEM-03`, `R-CLI-02`, `R-TGT-04`,
  `R-VM-01`). Never renumber — deprecate. Specs cite the R-IDs they satisfy.
- Real decisions get ADRs in `docs/adr/`. Decision feedback into a requirements
  doc gets a revision-log entry.
- Diagrams are PlantUML sources in `docs/spec/diagrams/`; never commit rendered
  images. Verify with `plantuml -checkonly docs/spec/diagrams/*.puml` before
  committing (apt-installable).
- Cite Mignis prior art as `secgroup/Mignis` and the CSF 2014 paper; cite the
  2020 gfw fixtures as `test/samp/<file>.gfw`.

## Workflow

- Develop on a feature branch; never commit directly to `master` (this repo's
  default branch) or `main`.
- Stacked roadmap (see `agents/HANDOFF.md`):
  1. Architecture, ADRs, requirements, diagrams, test plan (this branch).
  2. Go core compiler + self-learning CLI + unit/golden tests.
  3. Linux nftables/iproute2 + MikroTik RouterOS v7 backends + golden/syntax tests.
  4. QEMU VM test harnesses.
- **Push early when work spans machines**: a branch that exists only on one
  computer is invisible to every other session. Record in-flight branches under
  "In-flight claims" in `agents/HANDOFF.md`.
- **PR review**: every PR is reviewed per
  [`agents/REVIEW-PROCESS.md`](agents/REVIEW-PROCESS.md). Agents draft; Larry
  alone submits review verdicts and merges.

## Session handoff protocol (`agents/HANDOFF.md`)

Purpose: sessions run on different computers with no shared state; this file is
the only channel between them.

1. **Read it first** at the start of any session, right after this file.
2. **Update it** whenever you learn something a future session needs: state
   changes (what's merged, what's in flight), environment facts, decisions made
   with the user, dead ends that shouldn't be repeated.
3. **Keep it on the feature branch** with the work it describes. Do not commit
   it (or anything else) directly to `master`. After a PR merges, the next
   session reads HANDOFF from `master` and continues.
4. **Keep it lean**: newest session entry first, prune entries that no longer
   matter, target ≤ ~300 lines. It is working memory, not an archive — history
   lives in git.

## What this repository is not (yet)

The 2020 tree (`gfw.go`, `lex/`, `parser/`, `cmd/gfw`, `cmd/gfwlex`) is a partial
lexer/section-splitter for the 2020 syntax. It is **not** the v2 compiler.
Branch 2 replaces it; do not extend the 2020 packages except as a historical
reference while writing the new `internal/` tree.

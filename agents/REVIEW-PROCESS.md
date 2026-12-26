# PR review process — gfw mapping

The 5-stage process (prior art → risk lanes → synthesis → precheck + blind
arbiter → staged draft) governs. This file maps its generic terms to **gfw**.
Agents draft; **Larry makes every decision that counts** — he alone submits
review verdicts and merges.

Adapted from the same discipline used in `larryr/snarf`, for a Go compiler
rather than a Zig editor.

## Stage 1 — prior art and ground truth

- Prior art: closed/open PRs and issues, `agents/HANDOFF.md` dead-ends, the
  2020 tree (`lex/`, `parser/`, `test/samp/*.gfw`), Mignis (`secgroup/Mignis`,
  CSF 2014), and any previous review notes.
- Ground truth: `gh pr view --json headRefOid,baseRefName,files` and
  `git fetch` of the PR branch — never the PR body, never a local worktree.
  Cite `file:line` at the PR head.
- Canon handed to every lane: `CLAUDE.md`, `agents/HANDOFF.md`, the ADRs in
  `docs/adr/` (immutable once accepted), requirement R-IDs in
  `docs/requirements/`, and the spec sections in `docs/spec/` that the PR
  touches.
- Contract impact = ADRs, R-IDs, spec sections, golden files (any re-freeze
  needs Larry's sign-off), PlantUML sources, and the documented migration
  notes from the 18 `test/samp/*.gfw` fixtures.

## Stage 2 — lanes

Split by **this PR's** risk. Typical gfw lanes:

| Lane | Looks at |
|------|----------|
| **DSL / semantics** | Grammar vs `docs/spec/02-dsl-grammar.md`; IR vs `03-ir-and-semantics.md`; deny-priority and NAT semantics vs Mignis; dual-stack and routing. |
| **Targets** | nftables/iproute2 and RouterOS v7 lowering vs `04-backends.md`; feature-matrix honesty; atomic apply/rollback. |
| **CLI / agent UX** | Human/agent parity; `learn` topics; JSON schemas; exit codes; diagnostics. |
| **Build + gates** | Full matrix below. |

The build lane runs the FULL matrix for the branch's stage:

**Docs-only PRs (Branch 1):**

```
plantuml -checkonly docs/spec/diagrams/*.puml
# every R-ID cited in specs exists; every ADR filename matches CLAUDE.md
```

**Go compiler PRs (Branch 2+):**

```
gofmt -l .
go vet ./...
go test ./...
go test -fuzz=FuzzParse -fuzztime=10s ./internal/syntax   # once fuzz targets exist
```

**Backend PRs (Branch 3+):** golden compile of the migrated fixture set for
both targets; `nft -c -f` / RouterOS syntax check when the tool is available
on the review host (otherwise note the gap; QEMU is Branch 4).

**VM PRs (Branch 4):** QEMU harness boots both guests; at least one
packet-level allow and one deny per target, IPv4 and IPv6.

Re-review: re-check each earlier finding first — OPEN / FIXED / PARTIAL /
ACCEPTED.

## Stage 3 — synthesis

Merge lane notes into one finding list. Out-of-scope findings become issue
drafts handed to Larry, not review items on this PR.

## Stage 4 — precheck + arbiter

- Mechanical precheck per finding: citation points at the right code or doc
  at the PR head; the line is in the diff; the package is reachable from
  `cmd/gfw` or a `_test.go`; R-IDs and ADRs cited actually exist; golden
  diffs are explained; PlantUML still `-checkonly` clean.
- Arbiter: a model that did **not** coordinate this review, given ONLY the
  claim list with `file:line` — no severity, no reasoning, no lane notes.
  Coordinator resolves disagreements at the decisive line.

## Stage 5 — staging and the human decision

- Stage as a pending draft review (inline comments attached). If the active
  credential refuses, fall back to ONE ordinary PR comment titled
  `DRAFT REVIEW (not submitted — Larry decides)` with the same structure, or
  hand Larry the markdown directly.
- Body shape: action items only above a separator; Details below it with
  confidence, arbiter result, mechanism, and fix per point. Never re-list
  fixed items.
- The agent never submits a review verdict, never approves, never merges.
  Larry edits and chooses Comment / Approve / Request changes, and merges.
- Blockers accepted for now are filed as tracking issues (drafted for Larry)
  so the PR can land while the work stays tracked.

## Relation to the implementation pipeline

Design → test-plan → implementation → review is the project discipline.
This process covers every PR, including docs-only Branch 1 and later
implementation branches. A docs PR is reviewed against R-IDs, ADRs, internal
consistency, and PlantUML validity — not against unimplemented Go.

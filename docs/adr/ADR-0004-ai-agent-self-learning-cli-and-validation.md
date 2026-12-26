# ADR-0004 — AI-agent self-learning CLI and shared validation

Status: **Accepted** · Date: 2026-12-26 · Satisfies: R-OV-04, R-CLI-01..15, R-SEM-10, R-SEM-11, R-SEM-16

## Context

Larry asked for a clean CLI with a command that provides **self-learning
help**, so an AI agent or a human can discover grammar, idioms, examples,
and target capabilities from the binary. Verification, validation, and
explain must be the **same** for human and agent users. Output must be
human-readable and structured JSON.

A separate "agent API" or a pile of markdown that drifts from the compiler
would violate that. Embedding learn topics in the binary keeps one source
of truth next to the parser tables.

## Decision

1. **One binary, one checker.** `gfw check` / `explain` / `compile` run
   the same pipeline whether stdin is a TTY or a pipe. No agent-only
   flags that skip safety checks.
2. **`gfw learn [topic] [--json]`** is the self-learning command. Topics
   are listed in R-CLI-03. Content is compiled into the binary
   (`internal/learn`, `embed`).
3. **`--json` on check, compile, explain, learn, version.** Schemas are
   documented in spec 05 and retrievable via `gfw learn schema --json`.
4. **Stable exit codes** (R-CLI-06) so agents can branch without parsing
   English.
5. **Stable diagnostic codes** (`E-LEX-*`, `E-SYN-*`, `E-SEM-*`,
   `W-SEM-*`, `E-TGT-*`) in both text and JSON.
6. **Explain is IR-level.** Packet traces do not require applying the
   policy to a live box. VM tests confirm the backends honor the same
   verdicts.
7. **Non-interactive by default.** No prompts, no pager.

## Consequences

- Agents can bootstrap: `gfw learn`, `gfw learn grammar --json`,
  `gfw check --json policy.gfw`, `gfw explain --json ...`.
- Learn text must be updated in the same PR as grammar or CLI changes.
- JSON schemas are part of the compatibility surface; additive fields
  are allowed; removals need a version bump in the schema id.

## Alternatives rejected

- **Man pages only:** agents in sandboxes often lack `man`; Larry asked
  for a command on the binary.
- **HTTP API / MCP server:** out of scope for v1; CLI+JSON is enough.
- **Different validation for `--agent`:** forbidden by R-CLI-08.

## Revision log

- **2026-12-26** — accepted with Branch 1.

# S-01 — Architecture

Satisfies: R-OV-01..04, R-OV-06, R-DSL-19, R-SEM-01, R-SEM-18, R-CLI-01, R-TGT-07  
Decisions: ADR-0001, ADR-0002, ADR-0003, ADR-0004

Diagrams: [01-compiler-pipeline.puml](diagrams/01-compiler-pipeline.puml),
[02-package-boundaries.puml](diagrams/02-package-boundaries.puml)

## 1. Purpose

gfw is a batch compiler plus a discovery CLI. Input is a `.gfw` policy.
Output is diagnostics, an IR dump, an explain trace, learn text/JSON, or
target artifacts (nft + ip scripts, or RouterOS `.rsc`).

The 2020 packages (`lex/`, `parser/`, root `gfw.go`) are historical. The
v2 compiler lives under `internal/` as planned below. Branch 2 creates
that tree; this spec is the contract.

## 2. Compiler pipeline

```
.gfw (+ @include)
    → lex          internal/syntax
    → parse        internal/syntax     AST + spans
    → resolve      internal/sema       names, families, CIDR, ports
    → IR           internal/ir
    → check        internal/check      shadow, overlap, lockout, unused
    → explain      internal/explain    optional, same IR
    → lower        internal/backend/linux | mikrotik
    → artifacts    files or stdout
```

`gfw check` stops after `check`. `gfw compile` continues through lower.
`gfw explain` stops after check and runs the trace. `gfw learn` does not
read a policy unless the topic needs a schema example.

Failures produce `internal/diag` records and a non-zero exit (spec 05).
Later stages do not run if an earlier stage reported errors. Warnings do
not stop the pipeline unless `--strict`.

## 3. Package layout and boundaries

```
cmd/gfw                 CLI only: argv, stdin/stdout, exit codes
internal/syntax         lexer, parser, AST, positions, @include loader
internal/sema           resolution and IR build
internal/ir             IR types and dump
internal/check          safety and consistency checks
internal/explain        packet model vs IR
internal/backend        Target interface
internal/backend/linux
internal/backend/mikrotik
internal/learn          embedded topics
internal/diag           codes, text, JSON
```

**Import rules (strict):**

| Package | May import |
|---------|------------|
| `cmd/gfw` | any `internal/*` |
| `syntax` | `diag`, stdlib |
| `sema` | `syntax`, `ir`, `diag` |
| `ir` | stdlib (`net/netip`) |
| `check` | `ir`, `diag` |
| `explain` | `ir`, `diag` |
| `backend/*` | `ir`, `diag` |
| `learn` | stdlib, `embed` |
| `diag` | stdlib |

`syntax` never imports `backend`. `backend` never imports `syntax`.
`check` and `explain` never import backends. Tests may import anything
under `internal/`.

No package except `cmd/gfw` and the QEMU harness (`internal/vm`, Branch 4)
may execute `nft`, `ip`, `qemu`, or SSH.

## 4. Include loading

`@include` is resolved by `syntax` with a visited-path set. The AST is a
single merged compilation unit that retains origin spans (R-DSL-10,
R-DSL-19). Include search is relative to the including file; absolute
paths are rejected.

## 5. IR as the waist

Everything after `sema` speaks IR (spec 03). Backends must not re-parse
`.gfw`. Explain must not consult nft or RouterOS. That keeps human/agent
validation identical (R-CLI-08) and lets Branch 2 land before backends.

## 6. Error philosophy

- User mistakes → `diag` with code + span. Never panic.
- Internal bugs → exit 6, message `internal error`, plus optional
  `GFW_DEBUG=1` stack via stdlib.
- Backend tool failures (`nft -f`) → exit 5.

## 7. Trace to requirements

| Area | Requirements | Spec |
|------|--------------|------|
| DSL | R-DSL-* | S-02 |
| Semantics / IR | R-SEM-* | S-03 |
| Targets | R-TGT-* | S-04 |
| CLI / learn | R-CLI-* | S-05 |
| QEMU | R-VM-* | S-06 |
| Tests | all | S-07 |
| Decisions | R-OV-02..05 | ADR-0001..0005 |

## 8. Revision log

- **v1** (2026-12-26) — Branch 1.

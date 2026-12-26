# S-05 — CLI and agent UX

Satisfies: R-CLI-01..15, R-OV-04, R-SEM-11, R-SEM-16  
Decisions: ADR-0004

Diagram: [04-agent-cli-workflow.puml](diagrams/04-agent-cli-workflow.puml)

## 1. Invocation

```
gfw <command> [flags] [args]
gfw help [command]
gfw learn [topic] [--json]
```

Global flags: `--json`, `--strict`, `--color=auto|never|always`,
`--syntax-version` (prints `gfw-v2`).

No interactive prompts (R-CLI-14).

## 2. Commands

| Command | Purpose |
|---------|---------|
| `gfw check POLICY` | lex/parse/sema/check; no target output |
| `gfw compile POLICY --target linux\|routeros [--out DIR] [--emit=ir\|target]` | lower |
| `gfw explain POLICY --packet SPEC` | IR trace |
| `gfw learn [TOPIC]` | self-learning help |
| `gfw version` | versions and targets |
| `gfw apply POLICY --target linux` | optional; requires `nft`/`ip` (R-TGT-15) |
| `gfw help` | short command list; `learn` is the deep help |

`POLICY` may be `-` for stdin.

### Packet spec for explain

Text: `--family inet --iif lan --src 10.0.10.20 --dst 1.1.1.1 --proto tcp --dport 443 --ctstate new`

JSON stdin when `--json` and `--packet-json`.

## 3. Self-learning topics

| Topic | Contents |
|-------|----------|
| *(none)* | topic list + one-line each |
| `grammar` | EBNF from spec 02 + token notes |
| `idioms` | masquerade, DNAT, lockout, dual-stack iface, deny-priority |
| `examples` | complete policies that `check` accepts |
| `targets` | both targets, artifact names |
| `linux` | table/chain design, apply, `nft -f` |
| `routeros` | `.rsc` layout, `gfw:` comments, import |
| `diagnostics` | code catalog |
| `schema` | JSON schema ids and fields |
| `migrate` | 2020 fixture migration table |
| `exit-codes` | table in §5 |

`gfw learn grammar --json` returns `{ "topic":"grammar", "syntax":"gfw-v2", "ebnf":"..." }`.

Learn content is embedded. Updating grammar without updating learn is a
review defect.

## 4. JSON schemas (normative field lists)

Schema ids: `gfw.diag.v1`, `gfw.check.v1`, `gfw.compile.v1`,
`gfw.explain.v1`, `gfw.learn.v1`, `gfw.version.v1`.

### `gfw.check.v1`

```
{
  "schema": "gfw.check.v1",
  "ok": true,
  "syntax": "gfw-v2",
  "errors":   [ { "code":"E-SEM-NAME", "message":"...", "file":"...", "line":1, "col":1 } ],
  "warnings": [ { "code":"W-SEM-SHADOW", "message":"...", "file":"...", "line":1, "col":1 } ]
}
```

### `gfw.explain.v1`

Fields from spec 03 §10 plus `"schema":"gfw.explain.v1"`.

### `gfw.learn.v1`

```
{ "schema":"gfw.learn.v1", "topic":"idioms", "syntax":"gfw-v2", "body": { } }
```

`body` is topic-specific but documented under `gfw learn schema`.

Additive fields allowed. Removing or renaming fields requires a new
schema id (`v2`).

## 5. Exit codes

| Code | Meaning |
|------|---------|
| 0 | success (warnings allowed unless `--strict`) |
| 1 | usage / unknown command / bad flags |
| 2 | lex or parse error |
| 3 | semantic or safety check error |
| 4 | target lowering / unsupported feature |
| 5 | apply or external tool failure |
| 6 | internal error |

`--strict` turns warnings into exit 3.

## 6. Human vs agent parity

- Same subcommands, same checks, same exit codes.
- `--json` does not skip lockout, shadow, or family checks.
- Text mode is for humans; it is not a reduced checker.
- Color never carries the only copy of a diagnostic code; codes always
  appear in text (`E-SEM-LOCKOUT: ...`).

## 7. Streams

- Text: diagnostics on stderr; artifacts / explain / learn on stdout.
- JSON: one object on stdout; stderr may still carry internal logs if
  `GFW_DEBUG=1`.

## 8. Revision log

- **v1** (2026-12-26) — Branch 1.

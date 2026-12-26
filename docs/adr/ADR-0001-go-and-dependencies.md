# ADR-0001 — Go and dependencies

Status: **Accepted** · Date: 2026-12-26 · Satisfies: R-OV-03

## Context

gfw is a compiler and CLI. The 2020 tree already used Go (`go 1.13`, a
Pike-style lexer). Larry settled: **latest Go**; dependency taste similar to
snarf's ADR-0002 (stdlib first), then common libraries from Google / the Go
authors (`golang.org/x/...`) only when justified.

The compiler needs: lexing, parsing, IP/CIDR math, JSON, flags, tests, fuzzing,
file I/O, and (later) process execution of `nft`/`ip`/`qemu`. Almost all of
that is in the current standard library (`net/netip`, `encoding/json`, `flag`,
`testing`, `testing/fstest`, `os/exec`).

Temptations and the stdlib answer:

| Need | Tempting external | Decision |
|------|-------------------|----------|
| CLI framework | cobra, urfave/cli | stdlib `flag` + a tiny in-tree subcommand dispatcher |
| Config files | viper | not needed; policy is `.gfw` |
| Parser generator | participle, ANTLR, goyacc | hand-written recursive descent (language is small; diagnostics matter) |
| IP addresses | inet.af/netaddr | `net/netip` (Go 1.18+) |
| JSON | easyjson, etc. | `encoding/json` |
| Assertions | testify | `testing` + small helpers |
| Logging | zap, slog wrappers | `log/slog` |
| nftables netlink | google/nftables | **deferred**: v1 emits text for `nft -f`; a later ADR may adopt `github.com/google/nftables` if apply-from-process needs netlink. Not in the default dependency set. |
| SSH to CHR | golang.org/x/crypto/ssh | allowed when the QEMU harness needs SSH (`x/crypto` is a Go-authors library). Harness may also shell out to OpenSSH. Prefer `os/exec` + OpenSSH unless an ADR addendum records otherwise. |

## Decision

1. **Language:** latest stable Go. As of this ADR, that is **Go 1.27.5**.
   Branch 2 sets `go 1.27` in `go.mod` and documents the toolchain. Bumps
   are ordinary PRs that update `go.mod` and this ADR's revision log.
2. **Stdlib first.** New code imports the standard library unless a written
   justification exists.
3. **`golang.org/x/...` second.** Allowed when stdlib is missing a needed
   capability (example: `x/crypto/ssh` for the VM harness). Each new `x/`
   module is listed in the revision log of this ADR or in a superseding ADR.
4. **No other third-party modules** in the compiler or CLI without a new ADR.
   Test-only tools that are not imported (PlantUML, QEMU, `nft`, CHR images)
   are environment tools, not Go dependencies.
5. **Hand-written parser.** No parser generator.
6. **Docs-time tools** (PlantUML/Java) never become build dependencies.

## Consequences

- Fresh clone + Go builds the compiler with no module download in the
  common case.
- We own lexer, parser, IR, and lowering — appropriate for a language
  project.
- Apply-via-netlink is postponed; text + `nft -f` matches R-TGT-01.
- The 2020 `golang.org/x/net` indirect require in `go.mod` is leftover and
  is removed in Branch 2 unless a real `x/net` need appears.

## Alternatives rejected

- **Stay on Go 1.13 / 1.22:** contradicts "latest Go"; `net/netip` and
  fuzzing want a current toolchain.
- **Python (original Mignis):** Larry settled Go for this rewrite.
- **Cobra:** extra dependency and magic for a handful of subcommands.

## Revision log

- **2026-12-26** — accepted with Branch 1. Pin target: Go 1.27.x.
- **2026-12-26** — Branch 2 set `go 1.27` in `go.mod` (toolchain 1.27.5) and removed the unused 2020 `golang.org/x/net` require. No new `x/` modules.

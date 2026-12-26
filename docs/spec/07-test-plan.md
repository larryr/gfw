# S-07 — Test plan

Satisfies: all R-IDs via the matrix below  
Decisions: ADR-0001..0005

This plan is written **before** implementation (project discipline:
design → test plan → implementation → review). Branch 2–4 turn rows
into tests. A requirement without a test row is a plan defect.

## 1. Test classes

| Class | Where | Branch |
|-------|-------|--------|
| Unit | `internal/*_test.go` | 2+ |
| Fuzz | `FuzzParse`, `FuzzExplain` | 2 |
| Golden parse/IR | `testdata/v2/*.gfw` → IR dump | 2 |
| Golden backends | IR → `.nft` / `.rsc` | 3 |
| Semantic | table-driven check/explain | 2 |
| Migration | each `test/samp/*.gfw` | 2 |
| CLI/JSON | exit codes, schemas, learn topics | 2 |
| Syntax-check | `nft -c`, `.rsc` checker | 3 |
| QEMU e2e | packet matrix spec 06 | 4 |

2020 fixtures are **migration** inputs, not v2 parse goldens.

## 2. Commands (when the code exists)

```
gofmt -l .
go vet ./...
go test ./...
go test -fuzz=FuzzParse -fuzztime=30s ./internal/syntax
plantuml -checkonly docs/spec/diagrams/*.puml
go test -tags=qemu ./internal/vm/...
go test -tags=vm ./internal/vm/...
```

Docs-only Branch 1 gate: PlantUML `-checkonly` plus review of this
plan against R-IDs.

## 3. Matrix — DSL (`R-DSL-*`)

| ID | Test |
|----|------|
| R-DSL-01 | Parse a minimal v2 policy; reject empty file with E-SYN |
| R-DSL-02 | Each section parses; missing firewall is allowed only if documented; duplicate section E-SYN-DUP |
| R-DSL-03 | Reordered sections yield identical IR dump |
| R-DSL-04 | IPv6 host, prefix, `[v6]:port`; reject `2001:db8::1:80` as ambiguous/illegal port form |
| R-DSL-05 | Dual-stack iface + `vlan 10` |
| R-DSL-06 | Nested alias lists flatten in IR |
| R-DSL-07 | All four operators parse and reach IR actions |
| R-DSL-08 | `[.]`, SNAT addr, DNAT addr:port |
| R-DSL-09 | tcp/udp/icmp/icmpv6; port list with range |
| R-DSL-10 | `@include` success; cycle E-SYN-INCLUDE; quoted path required |
| R-DSL-11 | Comments and blanks ignored |
| R-DSL-12 | Sequences flatten; nested sequence E-SYN |
| R-DSL-13 | `routes` default + v6 + metric |
| R-DSL-14 | defaults drop vs reject; per-family |
| R-DSL-15 | Bad identifier rejected |
| R-DSL-16 | `native linux` kept; untagged `native { -A` → migrate diagnostic |
| R-DSL-17 | `gfw learn grammar` contains the EBNF productions named in spec 02 |
| R-DSL-18 | Table-driven: 18 fixtures → expected migrate class (accept-rewrite / error-with-hint) |
| R-DSL-19 | Diagnostic includes file:line:col and code |
| R-DSL-20 | No `--syntax=2020` flag (CLI usage test) |

## 4. Matrix — semantics (`R-SEM-*`)

| ID | Test |
|----|------|
| R-SEM-01 | Unknown name E-SEM-NAME; IR dump golden |
| R-SEM-02 | v4 src + v6 dst E-SEM-FAMILY |
| R-SEM-03 | `10.0.0.1/24` warns W-SEM-HOSTBITS; `--strict` fails |
| R-SEM-04 | port 0, range 90-80, alias cycle |
| R-SEM-05 | explain: deny beats allow regardless of source order; established accepted |
| R-SEM-06 | explain shows DNAT then filter on translated dest |
| R-SEM-07 | `ex_warning_overlap` migrated → W-SEM-OVERLAP / SHADOW |
| R-SEM-08 | overlap ifaces E-SEM-IFOVERLAP |
| R-SEM-09 | unreachable DNAT W-SEM-DNAT |
| R-SEM-10 | mgmt flow dropped → E-SEM-LOCKOUT; allowed → ok |
| R-SEM-11 | explain JSON matches text verdict |
| R-SEM-12 | unused alias W-SEM-UNUSED |
| R-SEM-13 | `local:22` is input path, not forward |
| R-SEM-14 | compile emits forwarding sysctl / ROS note when forwarding yes |
| R-SEM-15 | dual-stack policy produces v4 and v6 IR rules |
| R-SEM-16 | `--json` check lists codes |
| R-SEM-17 | `--strict` promotes W-SEM-SHADOW |
| R-SEM-18 | `--emit=ir` stable across runs |

## 5. Matrix — CLI (`R-CLI-*`)

| ID | Test |
|----|------|
| R-CLI-01 | `gfw version` runs |
| R-CLI-02 | each subcommand `-h` exits 0 |
| R-CLI-03 | `gfw learn` lists required topics |
| R-CLI-04 | each topic text and `--json` |
| R-CLI-05 | check/compile/explain `--json` parse as JSON with schema field |
| R-CLI-06 | golden exit codes for usage, syntax, sema, ok |
| R-CLI-07 | text diagnostics on stderr |
| R-CLI-08 | same policy, TTY vs pipe, same exit and JSON body |
| R-CLI-09 | check writes no nft/rsc |
| R-CLI-10 | compile `--target` required; unknown target exit 1 or 4 |
| R-CLI-11 | explain allow and deny fixtures |
| R-CLI-12 | every `learn examples` policy `check`s clean |
| R-CLI-13 | learn works with network disabled (no fetch) |
| R-CLI-14 | check never reads a prompt (timeout test) |
| R-CLI-15 | version mentions `gfw-v2` and both targets |

## 6. Matrix — targets (`R-TGT-*`)

| ID | Test |
|----|------|
| R-TGT-01 | golden `gfw.nft` contains `table inet gfw_filter` and destroy/recreate |
| R-TGT-02 | golden `gfw.ip` + sysctl; tc absent when no qos |
| R-TGT-03 | Branch 4 P-10; unit-test apply planner ordering |
| R-TGT-04 | dual-stack golden has IPv6 filter matches |
| R-TGT-05 | golden `.rsc` contains `/ip` and `/ipv6` firewall + address + route |
| R-TGT-06 | `.rsc` starts with remove `gfw:` items; adds `comment=gfw:` |
| R-TGT-07 | unsupported feature E-TGT-UNSUP on both backends |
| R-TGT-08 | matrix in spec 04 matches backend capability table test |
| R-TGT-09 | IPv4 NAT goldens; IPv6 NAT policy errors while matrix is `no`/`partial` |
| R-TGT-10 | VLAN golden both targets |
| R-TGT-11 | route golden both targets |
| R-TGT-12 | default drop last |
| R-TGT-13 | native fragment appears in output |
| R-TGT-14 | header hash changes when policy changes |
| R-TGT-15 | apply without `nft` → exit 5; compile still works |
| R-TGT-16 | `nft -c` when nft present; `.rsc` checker unit tests |

## 7. Matrix — QEMU (`R-VM-*`)

| ID | Test |
|----|------|
| R-VM-01 | Linux guest boots in harness |
| R-VM-02 | CHR v7 boots in harness |
| R-VM-03 | P-01..P-04 |
| R-VM-04 | topology has lan, wan, mgmt |
| R-VM-05 | cases run from `go test -tags=vm` or `-tags=qemu` |
| R-VM-06 | images.lock checksum verified before boot |
| R-VM-07 | P-09, P-10 |
| R-VM-08 | failed case leaves artifacts |
| R-VM-09 | shared case list filtered by matrix |
| R-VM-10 | spec 06 prerequisites listed in harness README |
| R-VM-11 | skip message when qemu missing |
| R-VM-12 | P-07, P-08 |

## 8. Fuzz and negative corpus

- `FuzzParse`: must not panic; errors are diagnostics.
- Negative corpus: truncated files, bad UTF-8, huge lists, IPv6/port
  ambiguity, `@include` of `/etc/passwd` (must reject absolute paths).

## 9. Golden freeze rule

IR, nft, and rsc goldens are frozen. A PR that changes a golden must
explain why in the PR body. Larry signs off on semantic golden changes.

## 10. Revision log

- **v1** (2026-12-26) — Branch 1 test plan, pre-implementation.

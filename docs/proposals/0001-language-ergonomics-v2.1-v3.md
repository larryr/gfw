# Proposal 0001 — Language ergonomics: v2.1 additive vs v3 breaking

Status: **Proposal (Draft for Discussion)** · Date: 2026-12-26  
Scope: **v2.1 additive** vs **v3 breaking** · Audience: Larry  
Depends on: [ADR-0002](../adr/ADR-0002-mignis-v2-dsl-router-firewall-dualstack.md),
[S-02](../spec/02-dsl-grammar.md), [S-03](../spec/03-ir-and-semantics.md)  
This note is **docs-only**. v2 grammar, goldens, and Go stay frozen until
Larry approves a follow-up ADR.

## 1. Header and status

gfw v2 already has the property that matters: a small Mignis-derived
language, **order-independent deny-over-allow**, dual-stack router +
firewall, and one IR that `check` / `explain` / `compile` share.

This proposal asks which **ergonomic** gaps can close as additive v2.1
syntax, and which changes would require a breaking v3.

| Track | Meaning |
|-------|---------|
| **v2.1** | New optional syntax. Every existing v2 `.gfw` file still parses, checks, and compiles to the same IR. |
| **v3** | Any change to operators, reserved tokens that steal current meaning, or the accepted shape of a v2 statement. Requires a new ADR that supersedes ADR-0002. |

### Non-goals

- No implementation in this PR. No parser, checker, backend, golden, or
  spec-02/03 edits.
- No Turing-completeness, macros, loops, conditionals, or inheritance.
- No silent 2020 compatibility mode (already rejected by ADR-0002).
- No change to deny-priority, established-by-default, or dual-stack as
  one policy.
- IPv6 NAT stays matrix-**no** until a later proof. P3 lets authors keep
  interface names on IPv4 masquerade rules.

## 2. KISS design principles and complexity budget

**Keep It Simple first.** Mignis’s strength is that a reviewer can read a
short policy and know the verdict without tracing rule order. Every
proposed addition must pay rent against that.

### Acceptance test (all must hold)

A feature ships only if **yes** to each:

1. **Shorter or clearer real policy?** Does a lab or home-router policy
   lose repeated ports, duplicated Linux vs RouterOS files, or hardcoded
   IPv4 CIDRs on dual-stack NAT?
2. **Safer to validate?** Can `gfw check` / `explain` prove the new
   construct with the same IR walk used today?
3. **Same tiny IR?** Does it lower to existing `Rule` fields (`Action`,
   `Dir`, `Src`/`Dst`, ports, proto, SNAT/DNAT, `Family`) plus at most a
   trivial optional annotation (`Log`, `Label`)?
4. **Reviewable in a diff?** Can a human or an agent using `gfw learn` /
   `gfw check` / `gfw explain` see the meaning on one line?
5. **Zero v2 breakage?** For v2.1: does every current golden still mean
   the same thing?

If a construct needs a new evaluation phase, a second IR, or target
conditionals inside `firewall`, it fails the budget.

### Prefer deletion of boilerplate over clever features

The v2 pain that shows up in-tree is accidental duplication:

- `testdata/v2/dualstack.gfw` still writes `lan [.] > wan`. Dual-stack
  `lan` splits to IPv4+IPv6 IR rules; IPv6 masquerade then fails
  `E-TGT-UNSUP`. Labs already work around this with a hardcoded prefix:
  `10.0.10.0/24 [.] > wan` (`testdata/vm/linux-lab.gfw`).
- `linux-lab.gfw` and `mikrotik-lab.gfw` are the same policy with
  `eth0`/`eth1`/`eth2` vs `ether3`/`ether2`/`ether1`.
- Ports such as `80`/`443` are repeated per rule; `aliases` cannot name
  a proto+port tuple.
- `options { mgmt ... }` is a single IR flow. A second `mgmt` line
  currently **overwrites** the first (`internal/sema` keeps one
  `Options.Mgmt`).
- `logging` is policy-wide. Explain and nft/ROS comments cannot name
  *why* one rule exists.

Those are the only gaps this note treats as in-budget for v2.1.

## 3. Why split v2.1 (additive) vs v3 (breaking)?

v2 is the contract in S-02 and ADR-0002. Agents already generate
`>` `<>` `/` `//` `[.]`. Goldens pin that surface. A mixed “maybe v2,
maybe new operators” release would force every policy, learn topic, and
fixture to move at once.

**Ship in v2.1 (additive, existing files unchanged):**

- New optional sections (`services`, `tests` or sibling `.gfwtest`,
  `bindings`).
- New optional prefixes or suffixes on a firewall statement (`ipv4` /
  `ipv6`, trailing `log`, trailing label).
- Relaxing a uniqueness accident (`mgmt` may repeat; each flow is
  checked).
- CLI flags that keep language meaning (`--bindings`, `--tests`).

**Reserve for v3 (if ever):**

- Replacing `>` `<>` `/` `//` `[.]`.
- Changing `/` from drop to something else, or making `//` a comment.
- Making family qualification mandatory.
- Nested sequences, expression language, or target `if` inside
  `firewall`.
- Any rewrite of a v2 statement that currently type-checks.

Rule of thumb: **if a v2 file’s bytes still compile to the same IR, it
can be v2.1. If a human must edit operators or tokens, it is v3.**

## 4. Proposed v2.1 enhancements (strictly additive, minimal surface)

Each item lowers into today’s IR. None of them change deny-priority.

### P1 — Named `services` aliases

Keep `aliases` purely L3 (hosts, prefixes, ranges, lists). Add a sibling
section for L4 tuples:

```
services {
    web  tcp:(80, 443)
    dns  (tcp, udp):53
    ssh  tcp:22
}

firewall {
    lan > wan:web
    lan > wan:dns
    *   > local:ssh
}
```

Resolution: a service name expands to the same port set + proto list a
rule can already write. IR `DstPorts` / `Proto` stay as they are. Nested
service lists are out of budget. A service name that collides with an
alias, interface, or reserved word is `E-SEM-DUP`.

**Why it pays:** one name, one edit, when HTTPS ports change. Reviewers
read `wan:web` faster than `wan:(80, 443) tcp`.

### P2 — Inline policy assertions (`expect`)

Today `gfw check` proves parse, names, families, lockout, and shadows.
Behavioral contracts (“this packet must allow / drop”) still require a
manual `explain` call.

**Recommended v2.1 shape: sibling `.gfwtest`**, auto-loaded by
`gfw check policy.gfw` when `policy.gfwtest` exists, or `--tests FILE`.
The compiled policy stays a policy.

```
# home.gfwtest
expect allow  10.0.10.20 -> 203.0.113.1:443 tcp
expect drop   10.0.10.66 -> 203.0.113.1:443 tcp
expect reject 192.0.2.10 -> local:22 tcp
expect allow  [2001:db8:10::20] -> [2001:db8:1::1]:443 tcp
```

Each `expect` is one `explain` call against the IR. Mismatch is
`E-SEM-EXPECT` (exit 3). JSON reuses `gfw.explain.v1` fields plus
`ok` / `want` / `got`.

An optional `tests { ... }` section inside the `.gfw` file is the same
statements, ignored by backends. The sibling file keeps production
policies limited to forwarding rules. Ship **one** surface: sibling
`.gfwtest` by default; inline `tests` only if Larry wants single-file
labs.

**Why it pays:** every edit re-checks behavioral contracts. Agents using
`gfw check` get a pass/fail from the contracts already written in the
policy suite.

### P3 — Family qualifier (`ipv4` / `ipv6`)

`defaults` already accepts `ipv4 drop` / `ipv6 reject`. Reuse those
keywords as an optional prefix on a firewall statement:

```
firewall {
    ipv4 lan [.] > wan          # masquerade IPv4 only
    lan      > wan              # allow both families (today’s split)
    ipv6 mypc6 > wan
    ipv4 *   / 10.0.10.66
}
```

Unqualified rules keep v2 meaning. `ipv4` / `ipv6` pins `Rule.Family`
**before** the mixed-alias split, so a dual-stack interface name can
appear on a NAT rule while the IPv4 prefix stays in `interfaces`.

If the qualifier disagrees with literal addresses (`ipv6 10.0.10.20 > wan`)
→ `E-SEM-FAMILY`. While IPv6 NAT remains matrix-`no`, `ipv6 lan [.] > wan`
still fails `E-TGT-UNSUP`. The qualifier selects family; backends keep
their capability matrix.

**Why it pays:** deletes the hardcoded-CIDR workaround while keeping
interface names as the author’s vocabulary.

### P4 — Multiple `mgmt` lockout guards

Allow `mgmt` to repeat. Each line is an independent lockout probe.
`check` fails if **any** declared management flow would drop/reject.

```
options {
    established yes
    mgmt 192.0.2.0/24     -> local:22 tcp
    mgmt 198.51.100.10    -> local:22 tcp     # bastion
    mgmt 2001:db8:2::/64  -> local:22 tcp     # IPv6 mgmt
}
```

IR: `Options.Mgmt` becomes `[]Flow` (or equivalent). Explain is unchanged.
Unset `mgmt` still warns `W-SEM-NOMGMT`.

**Compatibility note:** v2 parse already accepts repeated `mgmt`; sema
keeps the last flow only. v2.1 would start checking every line. A v2
file with two `mgmt` lines is already ill-specified; goldens use one.
Document the last-write-wins accident in the v2.1 ADR.

### P5 — Optional host/target device-binding override

Logical policy stays portable. Device names bind at compile time.

Keep v2 `interfaces` lines valid (`wan eth0 ...`). Add an optional
override so one file can compile for Linux and RouterOS:

```
interfaces {
    wan  wan  203.0.113.2/24  2001:db8:1::2/64
    lan  lan  10.0.10.1/24    2001:db8:10::1/64
    mgmt mgmt 192.0.2.1/24
}

bindings linux {
    wan  eth0
    lan  eth1
    mgmt eth2
}
bindings routeros {
    wan  ether3
    lan  ether2
    mgmt ether1
}
```

`--bindings FILE` may supply the same map from outside the policy.
`--target` selects the matching `bindings` block. If no bindings apply,
the v2 `device` field is used as today.

IR `Iface.Device` is still a string. Backends stay unaware of the
section. `native linux` / `native routeros` already tag target-specific
escape hatches; `bindings` follows that pattern and stays **out of**
`firewall`.

**Why it pays:** deletes the linux-lab / mikrotik-lab copy-paste.

### P6 — Optional per-rule `log` and human label

Trailing, optional, ignored by evaluation:

```
lan > wan:web log "lan https"
*   / evil    log "drop evil" label "block-evil"
```

IR: `Rule.Log bool`, `Rule.Label string`. Evaluation stays the same.
`explain` prints the label on matched ids. Linux: nft `comment` plus
`log prefix` when `log` is set (global `options { logging yes }` remains
the emit-all switch). RouterOS: `comment=gfw:<id>:<label>` and
`log=yes` on that rule.

No log levels, no rate limits, no structured fields. Those belong in
`native` if a site needs them.

### What we explicitly say NO to (KISS guardrails)

- Variables, arithmetic, or string interpolation in endpoints or ports.
- Nested sequences (`{ { ... } }`). Sequences stay a source grouping.
- Arbitrary boolean match ASTs (`and` / `or` / `not` trees). Lists
  already cover “these ports / these protos”.
- Target-specific conditionals inside `firewall` (`if linux`, `ifdef`).
  Use `bindings` + tagged `native`.
- Macros, includes-as-functions, rule templates, inheritance of
  policies.
- First-match ordered rules, or “this allow beats that deny”.
- A second explain engine for tests. `expect` is `explain`.
- Per-rule conntrack knobs. Established stays a policy option.
- Making `services` able to hold addresses. L3 stays in `aliases`.

## 5. Symbolic operator evaluation (candidate v3 or optional aliases)

v2 comments are `#` … end of line (S-02). The reject operator is still
`//`, which C-family readers treat as a comment. `/` is both the drop
operator and the CIDR separator (`10.0.10.0/24`). `>` is a shell
redirect when a policy line is pasted into a terminal. Those collisions
are the serious case for changing operators, and they belong in **v3**.

`options { mgmt SRC -> DST }` already uses `->`. An arrow redesign
either restyles `mgmt` in the same v3 ADR, or keeps `mgmt` and
`firewall` on one shared arrow vocabulary.

### Same 6-line snippet, four designs

The snippet covers the five core actions: allow one-way, allow two-way,
drop, reject, masquerade.

**Option A — Current Mignis v2**

```
lan [.] > wan
lan > wan:443 tcp
lan <> mgmt
* / evil
* // local:25 tcp
* > local:22 tcp
```

**Option B — Arrow-family symbolic**

```
lan [masq] -> wan
lan -> wan:443 tcp
lan <-> mgmt
* -x evil
* -! local:25 tcp
* -> local:22 tcp
```

(`~>` was also considered for masquerade; `[masq]` reads as NAT sugar
and stays close to today’s `[.]` / `[addr]` brackets.)

**Option C — Verb-first minimal keywords**

```
masq  lan -> wan
allow lan -> wan:443 tcp
allow lan <-> mgmt
drop  * -> evil
reject * -> local:25 tcp
allow * -> local:22 tcp
```

**Option D — Hybrid (keep `>` / `<>`; replace `/` `//` `[.]`)**

```
lan masq > wan
lan > wan:443 tcp
lan <> mgmt
* drop evil
* reject local:25 tcp
* > local:22 tcp
```

(`x>` / `!>` were scored as the symbolic hybrid: `* x> evil`,
`* !> local:25 tcp`. They save a few characters and lose the clarity
that made D worth doing. Prefer the verbs `drop` / `reject` / `masq`.)

### Scorecard

Scale: **5 = best**. Collision risk is scored as **5 = low collision**.

| Criterion | A v2 | B arrows | C verbs | D hybrid |
|-----------|:----:|:--------:|:-------:|:--------:|
| Visual clarity in diffs / review | 3 | 3 | **5** | **5** |
| Collision risk (`/` CIDR, `//` comment-lookalike, `>` redirect) | 2 | 4 | **5** | 4 |
| Conciseness | **5** | 4 | 3 | 4 |
| Newcomer learnability | 2 | 3 | **5** | 4 |
| AI-agent generation accuracy | 3 | 3 | **5** | 4 |
| Mignis continuity | **5** | 2 | 1 | 4 |
| **Total (max 30)** | **20** | **19** | **24** | **25** |

Notes:

- **A** wins continuity and conciseness. It loses on `/` vs CIDR, `//`
  vs comments, and `[.]` as unexplained sugar. Spec 02 already has to
  gloss `* // local:22 tcp`.
- **B** looks modern and still shares `->` with `mgmt`. `-x` / `-!`
  invent a new dialect. Weak v3 candidate.
- **C** is the easiest language to teach and for agents to emit. It
  spends tokens and leaves the Mignis look. `allow a -> b` also uses
  the `mgmt` arrow, which is acceptable if `mgmt` stays a flow spec.
- **D** keeps the two operators that already read well (`>` one-way,
  `<>` two-way) and replaces only the three tokens that cause review
  mistakes. Continuity stays high; learn topics change three rows.

### Recommendation

1. **v2.1 keeps Option A untouched.** Operator change is a breaking
   surface. Mixing new keywords (`ipv4`, `log`, `expect`) with new
   operators would make migration and `gfw learn` harder than either
   change alone.
2. **If Larry ever opens v3, Option D is the KISS winner.** It replaces
   `/` `//` `[.]` and keeps `>` / `<>`. Option C is the right
   alternative when the goal is English-first policies for newcomers
   and agents, with Mignis continuity as the secondary concern.
3. **Reject Option B.** It spends a breaking release on arrows that
   `mgmt` already uses, and writes deny as `-x`/`-!`.
4. Optional **aliases** (`drop` accepted as a synonym of `/`) fail the
   additive test. Two spellings for one action double the learn
   surface, split goldens, and train agents to emit mixed dialects.
   Synonyms belong in a v3 cut-over with a rewrite tool.

## 6. Other v3-only ideas (deferred unless proven needed)

These fail the current complexity budget. Record them so later drafts
treat them as v3 candidates.

### L3 prefix match vs L2/L3 interface-zone match (`iif` / `oif`)

Today an interface name in a rule means “this zone”: backends match
`iifname`/`oifname` **and** connected prefixes (S-04). That is the right
default for a stub router.

Multi-hop transit (packet enters `wan`, forwarded toward a prefix that
is not connected) can need “arrived on this iface” distinct from “source
address in this prefix”. That is a new match axis, new explain fields,
and a new shadowing dimension. Defer until a real multi-hop policy
cannot be written with current zone names + aliases.

### Blocklist-with-exception ergonomics

Deny-priority already expresses “drop `evil`, except …” only awkwardly,
because a matching deny always wins. A first-class `except` would invert
Mignis and pull the language toward ordered ACLs.

Default-deny + explicit allows is the intended shape. Revisit when
real multi-branch policies show that pattern failing in review.

## 7. Decision questions for Larry

Answer in a few minutes; each is yes/no or A/B.

1. **v2.1 track:** Approve P1–P6 as an additive language ADR, with v2
   operators frozen? **Yes / No**
2. **P2 shape:** Behavioral contracts as sibling **`.gfwtest`** (policy
   file stays a policy), or inline **`tests { }`**? **`.gfwtest` / inline**
3. **P5 shape:** Optional in-file **`bindings linux|routeros`** (same
   tagging as `native`), or **`--bindings FILE` only**? **in-file / flag-only**
4. **Operators:** Keep Option A for the life of v2, and treat any
   operator change as v3? **Yes / No**
5. **If v3 ever happens:** Prefer **Option D** (keep `>` `<>`, replace
   `/` `//` `[.]`) or **Option C** (verb-first)? **D / C / neither, keep A**

Deferred unless you say otherwise: `iif`/`oif` split, and
blocklist-with-exception.

## Revision log

- **2026-12-26** — draft for discussion. Docs-only; v2 remains frozen.

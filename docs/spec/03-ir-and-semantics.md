# S-03 — IR and semantics

Satisfies: R-SEM-01..18, R-DSL-07, R-DSL-08, R-CLI-11  
Decisions: ADR-0002, ADR-0004

Diagram: [03-ir-and-lowering.puml](diagrams/03-ir-and-lowering.puml)

## 1. IR goals

The IR is target-independent, family-aware, and dumpable
(`gfw compile --emit=ir`). Backends and explain consume only IR.

## 2. IR sketch

```
Policy
  Options { Established, Logging, Forwarding, DefaultRules, Mgmt *Flow }
  Interfaces []Iface { Name, Device, VLAN, Prefixes []netip.Prefix, Ignore }
  Aliases map[string]Set   // flattened address/prefix/range sets, per family
  Routes []Route { Family, Dst, Via, Dev, Metric }
  Rules []Rule             // normalized, each with stable ID r1, r2, ...
  Defaults { V4, V6 }      // Drop | Reject
  Native { Linux, RouterOS []string }

Rule
  ID, Origin span
  Action   Allow | Drop | Reject
  Dir      OneWay | TwoWay
  Src, Dst MatchEnd          // Ifaces, addrs, Local, Any
  SrcPorts, DstPorts PortSet
  Proto    []Proto
  SNAT     *NAT              // Masq | Addr | AddrPort
  DNAT     *NAT
  Family   V4 | V6 | Unspec  // Unspec only if both ends are Any/Local without addrs
```

Two-way rules (`<>`) stay one IR rule; backends emit both directions.
Sequences flatten into ordinary rules; sequence is a source grouping
only (same as 2020 intent: readability, not a different semantics).

## 3. Name resolution

1. Interface names, alias names, `local`, `*`.
2. Alias expansion is recursive; cycles → `E-SEM-CYCLE`.
3. An alias used as an endpoint contributes its address set. If the set
   is mixed family, the rule splits into v4 and v6 IR rules, or errors
   if a port/proto makes the split unsafe (`icmp` vs `icmpv6`).
4. `local` is the set of addresses on all non-ignore interfaces, plus
   the host itself.

## 4. Type, CIDR, and port checks

| Check | Code | Default |
|-------|------|---------|
| Bad prefix length | E-SEM-CIDR | error |
| Host bits set | W-SEM-HOSTBITS | warn, mask; `--strict` error |
| Port 0 or >65535 | E-SEM-PORT | error |
| Range low>high | E-SEM-RANGE | error |
| Family mix in one match | E-SEM-FAMILY | error |
| `icmp` with IPv6-only ends | E-SEM-FAMILY | error |
| Unknown name | E-SEM-NAME | error |
| VLAN out of 1..4094 | E-SEM-VLAN | error |
| Route via unknown / wrong family | E-SEM-ROUTE | error |

## 5. Evaluation model (Mignis, extended)

For a first packet of a flow (after DNAT lookup on the original dest):

1. If any **drop/reject** rule matches the (possibly DNATed) flow → that
   verdict. Reject vs drop is the matching deny's operator; if several
   match, reject wins over drop.
2. Else if any **allow** or **NAT+allow** rule matches → accept, apply
   SNAT if the rule carries it.
3. Else if `established` and the packet is established/related → accept.
4. Else apply `defaults` for that family.

Rule **source order does not affect** steps 1–2. Backends MUST emit
deny rules before allow rules so the target's first-match engines
implement this model.

Forwarding vs local:

- `local` on dest → input path
- `local` on src → output path
- otherwise → forward path, which requires a route (connected or
  `routes` / default)

Explain uses this model (R-SEM-11).

## 6. Shadowing, overlap, conflict

The checker compares IR rules pairwise within the same family and path
class (input/output/forward) using set inclusion on addresses, ports,
and protocols.

| Finding | Code | Meaning |
|---------|------|---------|
| Allow completely covered by deny | W-SEM-SHADOW | allow never fires |
| Allow completely covered by broader allow | W-SEM-SHADOW | redundant |
| Overlap with different actions, neither side denies | W-SEM-OVERLAP | e.g. `ex_warning_overlap.gfw` |
| Two DNATs match the same original dest with different translations | E-SEM-NATCONFLICT | error |
| SNAT rules overlap with different translations | W-SEM-NAT | warn |

`--strict` promotes `W-SEM-*` to errors (R-SEM-17).

## 7. Interface overlap

Two non-ignore interfaces whose connected prefixes overlap in the same
family → `E-SEM-IFOVERLAP` (R-SEM-08).

## 8. DNAT reachability

If a DNAT match address is not local and not on the receiving
interface's prefixes, warn `W-SEM-DNAT` (R-SEM-09), as in
`ex_warning_dnat.gfw`.

## 9. Management lockout guard

If `options { mgmt SRC -> DST[:port] [proto] }` is set:

- Build the flow from SRC to DST.
- Run explain on the IR (input path if DST is local).
- If the verdict is drop/reject, `E-SEM-LOCKOUT`.

If `mgmt` is unset, `W-SEM-NOMGMT` (warning only).

QEMU tests also prove the live path (R-VM-12).

## 10. Explain / trace model

Input (CLI flags or JSON):

```
family, iif, oif, src, dst, sport, dport, proto, ctstate
```

Output:

```
verdict: accept|drop|reject
matched_deny: [rule ids]
matched_allow: [rule ids]
dnat: {addr, port} | null
snat: {addr, port} | masquerade | null
route: {dst, via, dev} | connected | local
steps: [ {phase, detail} ]
```

Phases: `parse-packet`, `dnat`, `deny`, `allow`, `established`,
`defaults`, `route`, `snat`.

The same structure is printed as text or JSON (spec 05). Agents must
not need a different explain command.

## 11. IR dump

`--emit=ir` writes a deterministic text or JSON encoding (sorted maps,
stable rule ids assigned in source order after include expansion).
Golden tests pin this dump.

## 12. Revision log

- **v1** (2026-12-26) — Branch 1.

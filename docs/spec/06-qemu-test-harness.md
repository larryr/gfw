# S-06 — QEMU test harness

Satisfies: R-VM-01..12, R-TGT-03, R-TGT-16, R-SEM-10  
Decisions: ADR-0005

Diagram: [05-qemu-test-topology.puml](diagrams/05-qemu-test-topology.puml)

## 1. Goals

Prove that compiled policies **forward, filter, NAT, and route** on a
real Linux nftables stack and on RouterOS v7 CHR, for IPv4 and IPv6.
Host golden tests are not a substitute (ADR-0005).

Implemented on Branch 4. This spec is the contract.

## 2. Host prerequisites

- `qemu-system-x86_64`
- KVM if `/dev/kvm` is usable; else TCG
- `ssh` / `scp` (or `x/crypto/ssh` if a later ADR log allows it)
- Image fetch tool (`curl`) and checksums in `testdata/vm/images.lock`
- Linux guest needs cloud-init or a prepared disk with nftables,
  iproute2, and an SSH key injected by the harness

Images are **not** committed.

## 3. Topology

One DUT guest, three L2 segments (QEMU socket or tap netdevs):

| NIC | Role | Example IPv4 | Example IPv6 |
|-----|------|--------------|--------------|
| 0 | mgmt | 192.0.2.0/24 | optional |
| 1 | lan | 10.0.10.0/24 | 2001:db8:10::/64 |
| 2 | wan | 203.0.113.0/24 | 2001:db8:1::/64 |

Peers:

- **lan-client** — namespace or small VM on lan
- **wan-peer** — namespace or small VM on wan (can be the DNAT target's
  opposite)
- **mgmt-client** — host or VM on mgmt, used for SSH and lockout tests

The same topology is used for Linux DUT and CHR DUT; only the guest
image and apply method change.

## 4. Linux guest boot and provision

1. Boot pinned image with three NICs, serial console log to
   `artifacts/linux/serial.log`.
2. Wait for SSH on mgmt.
3. Ensure `nft` and `ip` exist (fail if missing).
4. Copy `gfw.nft`, `gfw.ip`, `gfw.sysctl`.
5. Apply sysctl, `ip -batch` (IPv6 lines via `ip -6 -batch`), `nft -f`.
6. Run packet cases from peers (`ping`, `nc`, or a tiny static probe).
7. Collect `nft list ruleset`, `ip addr`, `ip route`.

## 5. MikroTik CHR v7 boot and provision

1. Boot pinned CHR disk with three NICs.
2. Complete first-boot (admin user from harness config; no default
   empty password left in place).
3. SCP `gfw.rsc`; `/import`.
4. Run the same packet cases where the feature matrix says `yes`.
5. Collect `/export` and serial log.

CHR download terms are the operator's; `images.lock` records version
and hash.

## 6. Packet-level runner

Host driver (Go, build tag `qemu`):

```
for case in cases:
  apply policy
  send packet from peer
  assert allow or deny (and NAT translation if specified)
```

Minimum cases (each target, unless matrix says no):

| ID | Case |
|----|------|
| P-01 | lan → wan IPv4 allow |
| P-02 | wan → lan IPv4 deny (default) |
| P-03 | lan → wan IPv6 allow |
| P-04 | wan → lan IPv6 deny |
| P-05 | masquerade: wan-peer sees DUT wan address |
| P-06 | DNAT: wan → published port reaches lan host |
| P-07 | mgmt SSH still works after apply |
| P-08 | policy that drops mgmt fails `gfw check` (no VM needed) and is refused by the runner |
| P-09 | apply second policy, retest P-01/P-02 |
| P-10 | rollback/reapply previous Linux nft after a deliberate bad `nft -f` |

## 7. Artifacts

On failure or always under `--keep`:

```
artifacts/<target>/<case>/
  serial.log
  nft.ruleset or ros.export
  compile/
  pcap/   (if tcpdump available)
```

## 8. Timeouts and skip

- KVM boot budget: 3 minutes (see `test/vm/README.md`).
- TCG: 12 minutes.
- If QEMU missing: `go test -tags=vm` and `go test -tags=qemu` skip
  with a clear message (R-VM-11).
- Fast Linux smoke: the same packet cases may run with a netns DUT
  (`TestLinuxNetnsPacketLab`) when QEMU is unnecessary. CHR still
  requires a QEMU guest.
- One-command instructions: [`test/vm/README.md`](../../test/vm/README.md).

## 9. Relation to the old Vagrant stub

`tool/vmenv/mignisdev` is a 2020 Alpine Vagrantfile, not this harness.
Branch 4 replaces the lab story; do not extend Vagrant for v2.

## 10. Revision log

- **v1** (2026-12-26) — Branch 1.
- **v1.1** (2026-12-26) — Branch 4 harness, netns smoke, boot budgets.

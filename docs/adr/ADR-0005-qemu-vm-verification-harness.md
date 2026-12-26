# ADR-0005 — QEMU VM verification harness

Status: **Accepted** · Date: 2026-12-26 · Satisfies: R-OV-05, R-VM-01..12

## Context

Golden nft/rsc text can be wrong in the same way twice. Packet-level
behavior (forwarding, NAT, IPv6 ND, RouterOS import) needs a real kernel
and a real RouterOS. Larry asked for reproducible **QEMU** harnesses for
Linux (nftables+iproute2) and **MikroTik CHR v7**.

The 2020 tree only has a Vagrant Alpine stub (`tool/vmenv/`), which is
not a packet lab and does not include CHR.

## Decision

1. **QEMU is the VM runtime** for both guests. Vagrant is not the v2
   harness (the old stub may remain as historical until Branch 4 deletes
   or replaces it).
2. **Two guests:**
   - Linux: pinned cloud/server image with nftables + iproute2.
   - MikroTik CHR v7: pinned CHR disk image from MikroTik.
3. **Host-driven tests.** The host compiles a policy, copies artifacts
   in, applies, injects packets from peer endpoints, asserts allow/deny
   and NAT, collects logs.
4. **Topology** (spec 06): DUT with at least lan, wan, and mgmt NICs;
   IPv4 and IPv6 on the data paths.
5. **Images are fetched and checksummed, never committed.**
6. **KVM when `/dev/kvm` exists; TCG fallback** with a documented timeout
   multiplier. CI may skip VM tests explicitly when QEMU is absent
   (R-VM-11).
7. **Branch 4 implements the harness.** Branches 1–3 must not claim
   packet-level proof.

## Consequences

- Integration tests are slower and environment-sensitive; they are a
  separate `go test` tag or make target (`-tags=qemu`).
- CHR licensing/download terms are the operator's responsibility; the
  harness documents the fetch URL pattern and version pin.
- Nested virt may be missing in some agent VMs; HANDOFF records that.

## Alternatives rejected

- **Host network namespaces only:** good for Linux, cannot run RouterOS.
- **Vagrant/VirtualBox:** heavier, weaker CI story, not what Larry asked.
- **Hardware lab only:** not reproducible for agents.

## Revision log

- **2026-12-26** — accepted with Branch 1.

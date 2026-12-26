# R-06 — QEMU verification harness

Status: **Draft v1** · Decision: ADR-0005

## Requirements

| ID | Requirement |
|----|-------------|
| R-VM-01 | The project SHALL provide a reproducible QEMU harness for a Linux guest with nftables and iproute2. |
| R-VM-02 | The project SHALL provide a reproducible QEMU harness for MikroTik CHR running RouterOS v7. |
| R-VM-03 | Each harness SHALL boot unattended, apply a compiled policy, and run packet-level tests (at least TCP/UDP/ICMP allow and deny) for IPv4 and IPv6. |
| R-VM-04 | The lab topology SHALL include at least: the device-under-test, a "lan" client, a "wan" peer, and a management path used by the lockout tests. |
| R-VM-05 | Tests SHALL be driven from the host (`go test` or a `gfw` test helper), not by hand-typed guest commands. |
| R-VM-06 | Images SHALL be pinned (Linux cloud image checksum; CHR version). Images are not committed to git. |
| R-VM-07 | The harness SHALL support apply → test → rollback/reapply of a second policy, proving atomicity or documented RouterOS import behavior. |
| R-VM-08 | Failure artifacts (serial logs, `nft list ruleset`, `/export`, packet captures) SHALL be saved under a host directory for diagnosis. |
| R-VM-09 | The same integration cases SHOULD run against both targets where the feature matrix says both implement the feature. |
| R-VM-10 | Harness documentation (spec 06) SHALL list host prerequisites: QEMU, optionally KVM, SSH, and image fetch. |
| R-VM-11 | CI MAY skip VM tests when `/dev/kvm` or QEMU is absent; the skip MUST be explicit. Unit/golden tests still run. |
| R-VM-12 | Management lockout tests SHALL prove that a policy which would drop the declared mgmt flow fails `check`, and that a valid mgmt flow still reaches the guest after apply. |

## Open questions

- OQ-VM-1: One VM with multiple NICs vs several VMs? *Stance: one DUT VM
  plus lightweight peer namespaces or peer VMs; spec 06 picks the concrete
  topology. Prefer QEMU + tap/socket netdevs for reproducibility.*

## Revision log

- **v1** (2026-12-26) — initial.

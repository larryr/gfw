# VM test harness (Branch 4 + Branch 5)

Packet-level proof for compiled gfw policies on a Linux nftables router
and on MikroTik RouterOS v7 CHR. Spec: [`docs/spec/06-qemu-test-harness.md`](../../docs/spec/06-qemu-test-harness.md).

Default `go test -race ./...` runs only the fast harness unit tests
(images.lock, cloud-init, QEMU argv, lab policy compile, example
policies, P-08 lockout). Live labs need the `vm` (or `qemu`) build tag.

## Prerequisites

- Go 1.27+
- `ip` (iproute2), `nft` (nftables), `python3`, passwordless `sudo` or root
- Linux netns smoke: the tools above
- QEMU guests: `qemu-system-x86_64`, `qemu-img`, `cloud-localds` or `genisoimage`, `ssh`, `scp`, `ssh-keygen`
- KVM if `/dev/kvm` is usable; otherwise TCG (slower)
- Network access to fetch pinned images on first run (images are not committed)

CHR download terms are the operator's. `testdata/vm/images.lock` pins
Ubuntu 24.04 cloud image `20261215` and CHR `7.25.3` with SHA-256.

## One-command runs

From the repository root:

```sh
# Fast unit tests (also part of go test -race ./...)
go test ./internal/vm ./examples

# Linux netns packet lab (no QEMU). Applies gfw.sysctl / gfw.ip / gfw.nft.
go test -tags=vm -timeout 10m -count=1 ./internal/vm -run TestLinuxNetnsPacketLab

# Linux QEMU guest + packet matrix P-01..P-10
go test -tags=vm -timeout 30m -count=1 ./internal/vm -run TestLinuxQEMUPacketLab

# MikroTik CHR v7 QEMU guest + import + packet matrix
go test -tags=vm -timeout 30m -count=1 ./internal/vm -run TestMikroTikCHRPacketLab

# Scenario A: home multi-zone router (Linux QEMU)
go test -tags=vm -timeout 30m -count=1 ./internal/vm -run TestScenarioAHomeLinux

# Scenario A: home multi-zone router (MikroTik CHR v7 QEMU)
go test -tags=vm -timeout 30m -count=1 ./internal/vm -run TestScenarioAHomeCHR

# Scenario B: two live routers (Linux HQ + CHR Branch A) over a transit bridge
go test -tags=vm -timeout 45m -count=1 ./internal/vm -run TestScenarioBMultiBranch

# Scenario C: two live Linux gateways (on-prem + cloud edge)
go test -tags=vm -timeout 45m -count=1 ./internal/vm -run TestScenarioCCloudHybrid

# Everything tagged (skips QEMU cases with a clear message if qemu is absent)
go test -tags=vm -timeout 90m -count=1 ./internal/vm

# Same tag as spec 07
go test -tags=qemu -timeout 90m -count=1 ./internal/vm
```

Make targets:

```sh
make -C test/vm test          # unit tests
make -C test/vm netns         # Linux netns packets
make -C test/vm qemu-linux    # Linux QEMU
make -C test/vm qemu-chr      # CHR v7 QEMU
make -C test/vm scenario-a    # home lab Linux + CHR
make -C test/vm scenario-b    # multi-branch two-VM
make -C test/vm scenario-c    # hybrid cloud two-VM
make -C test/vm qemu          # all tagged labs
```

## Topology

Branch 4 one-DUT lab (spec 06):

| Role | IPv4 | IPv6 |
|------|------|------|
| lan client | 10.0.10.20/24 via 10.0.10.1 | 2001:db8:10::20/64 |
| wan peer | 203.0.113.1/24 | 2001:db8:1::1/64 |
| mgmt client | 192.0.2.10/24 | — |
| DUT wan | 203.0.113.2 | 2001:db8:1::2 |
| DUT lan | 10.0.10.1 | 2001:db8:10::1 |
| DUT mgmt | 192.0.2.1 | — |

Linux device names: `eth0` wan, `eth1` lan, `eth2` mgmt.
CHR names: `ether1` mgmt, `ether2` lan, `ether3` wan.

Branch 5 scenarios apply the real [`examples/`](../../examples/README.md) policies:

- **A Home lab:** WAN, LAN, IoT, guest, mgmt. Linux `home-router.gfw` and CHR `home-router-chr.gfw`.
- **B Multi-branch:** HQ Ubuntu router + Branch A CHR, shared transit `10.255.0.0/24`, HQ LAN/DMZ and Branch LAN peers.
- **C Hybrid:** on-prem Linux GW + cloud-edge Linux GW, transit `10.255.1.0/24`, Internet / app / DB / on-prem LAN peers.

Peers are Linux network namespaces. Routers are QEMU guests.

## Images and cache

```sh
# Optional prefetch
./scripts/vm-fetch-images.sh
```

Cache directory: `$GFW_VM_CACHE` or `.cache/vm/`. Each boot verifies
SHA-256 against `testdata/vm/images.lock` (R-VM-06).

## Timeouts

| Accel | Linux boot budget | CHR boot budget |
|-------|-------------------|-----------------|
| KVM | 3 minutes | 3 minutes |
| TCG | 12 minutes | 12 minutes |

Set `GFW_VM_KEEP=1` to retain work directories. Failure artifacts land
under `artifacts/<target>/<case>/` (serial log, nft ruleset or `/export`).

## Skip behaviour

- Missing `qemu-system-x86_64`: QEMU tests skip with an explicit message (R-VM-11).
- Missing `ip`/`nft`/sudo: netns and QEMU packet tests skip.
- `GFW_VM_SKIP_QEMU=1`: skip QEMU guests; netns smoke can still run.
- `go test ./...` never starts VMs.

## What each lab proves

- **Linux netns / QEMU:** compile `--target linux`, apply sysctl + `ip -batch` + `nft -f`, then P-01..P-06 (IPv4/IPv6 allow and deny, masquerade, DNAT). QEMU also runs P-07 mgmt SSH. P-09 reapplies a deny policy. P-10 feeds a bad `nft -f` and checks the previous ruleset still forwards.
- **CHR QEMU:** serial first-boot, SSH, `/import gfw.rsc` with no syntax/runtime errors, idempotent re-import of `gfw:` tagged objects, then the same packet cases the feature matrix marks `yes`.
- **P-08:** `testdata/vm/lockout.gfw` fails `check` with `E-SEM-LOCKOUT` and is refused by the runner. No VM required.
- **Scenario A:** LAN→WAN/IoT allow, IoT/Guest→LAN deny, Guest WAN HTTPS allow and SSH deny, masquerade, DNAT, IPv6, mgmt SSH.
- **Scenario B:** Branch LAN → HQ SMB across two routers, forbidden HQ port drop, HQ→Branch, DMZ DNAT, DMZ→corp isolation, IPv6 multi-hop, masquerade.
- **Scenario C:** Internet→app DNAT, Internet→DB deny, on-prem→app multi-hop, on-prem→DB deny, DB→Internet deny, app→Postgres allow.

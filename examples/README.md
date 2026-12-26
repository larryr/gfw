# Example policies

Progressive gfw v2 policies, from a home lab to a multi-branch SMB and a
hybrid cloud gateway. Every complete policy below is dual-stack, sets
`options.mgmt` (lockout-safe SSH), and is checked in CI with
`gfw check --strict`.

Addresses use RFC 5737 / RFC 3849 documentation prefixes so the same
files can be applied in the QEMU labs under [`test/vm/`](../test/vm/README.md).

Linux examples use `ethN` names. MikroTik variants use `etherN` names
that match the QEMU CHR NIC order.

## Tiers

| Tier | Directory | What it shows |
|------|-----------|----------------|
| 1 Home lab | [`01-home-lab/`](01-home-lab/) | WAN, trusted LAN, IoT, guest, mgmt; masquerade; DNAT |
| 2 Single-branch SMB | [`02-smb-single-branch/`](02-smb-single-branch/) | Corp, DMZ, guest; port lists; DMZ egress |
| 3 Multi-branch SMB | [`03-smb-multi-branch/`](03-smb-multi-branch/) | `@include` fragments; HQ + two branches; transit routes |
| 4 Hybrid cloud | [`04-cloud-hybrid/`](04-cloud-hybrid/) | On-prem GW + cloud edge; app/DB tiers; site-to-site |

## 1. Home network lab

```
          WAN 203.0.113.0/24
                 |
            [home-router]
           /     |     \     \
        LAN    IoT   Guest   Mgmt
     10.0.10/24 10.0.20/24 10.0.30/24 192.0.2.0/24
```

- LAN → WAN and LAN → IoT allowed; IoT → LAN and Guest → LAN have no allow, so default-drop blocks initiation while established replies still return
- Guest → WAN DNS/HTTP/HTTPS only
- IPv4 masquerade; IPv6 filtered (no IPv6 NAT)
- DNAT WAN:443 and WAN:51820 to `homeserver` 10.0.10.20

```sh
gfw check --strict examples/01-home-lab/home-router.gfw
gfw compile --strict --target linux examples/01-home-lab/home-router.gfw
gfw compile --strict --target mikrotik examples/01-home-lab/home-router-chr.gfw
gfw explain examples/01-home-lab/home-router.gfw --iif lan --src 10.0.10.20 --dst 1.1.1.1 --proto tcp --dport 443
gfw explain examples/01-home-lab/home-router.gfw --iif iot --src 10.0.20.20 --dst 10.0.10.20 --proto tcp --dport 443
gfw explain examples/01-home-lab/home-router.gfw --iif wan --src 203.0.113.9 --dst 203.0.113.2 --proto tcp --dport 443
```

## 2. Small office / single branch

```
 WAN -- [office-router] -- corp 10.10.0.0/24
              |-------- dmz  10.10.10.0/24  (web/mail 10.10.10.20)
              |-------- guest 10.10.30.0/24
              |-------- mgmt  192.0.2.0/24
```

DMZ publishes HTTP/HTTPS/SMTP via DNAT. DMZ may only egress DNS and
HTTP/HTTPS. Guest is isolated from corp and DMZ. SSH is allowed from
the management prefix (and corp) so apply cannot lock the operator out.

```sh
gfw check --strict examples/02-smb-single-branch/office-router.gfw
gfw compile --strict --target linux examples/02-smb-single-branch/office-router.gfw
gfw compile --strict --target mikrotik examples/02-smb-single-branch/office-router.gfw
gfw explain examples/02-smb-single-branch/office-router.gfw --iif wan --src 203.0.113.9 --dst 203.0.113.2 --proto tcp --dport 443
```

## 3. Multi-branch SMB

Shared fragments:

- [`common/mgmt.gfw`](03-smb-multi-branch/common/mgmt.gfw) — forwarding + mgmt SSH
- [`common/services.gfw`](03-smb-multi-branch/common/services.gfw) — site prefixes and hosts

```
 Branch A 10.20.0.0/24 ---- transit 10.255.0.0/24 ---- HQ corp 10.10.0.0/24
 Branch B 10.30.0.0/24 ----        ^                 HQ DMZ  10.10.10.0/24
                                   |
                              HQ router (Linux names)
                         Branch B example uses RouterOS ether names
```

Branch LAN may reach HQ HTTPS, SMB, and SSH. Branch-to-branch is denied.
HQ has static routes to both branch prefixes.

```sh
gfw check --strict examples/03-smb-multi-branch/hq-router.gfw
gfw check --strict examples/03-smb-multi-branch/branch-a-router.gfw
gfw check --strict examples/03-smb-multi-branch/branch-b-router.gfw
gfw compile --strict --target linux examples/03-smb-multi-branch/hq-router.gfw
gfw compile --strict --target mikrotik examples/03-smb-multi-branch/branch-b-router.gfw
gfw explain examples/03-smb-multi-branch/branch-a-router.gfw --iif lan --src 10.20.0.20 --dst 10.10.0.20 --proto tcp --dport 443
```

`branch-a-router-chr.gfw` is the same Branch A intent with CHR `etherN`
names for the multi-VM lab.

## 4. Hybrid branch + cloud gateway

Shared [`common/defs.gfw`](04-cloud-hybrid/common/defs.gfw) and
[`common/mgmt.gfw`](04-cloud-hybrid/common/mgmt.gfw).

```
 Internet -- [cloud-edge] -- app 10.50.10.0/24 -- db 10.50.20.0/24
                  |
            transit 10.255.1.0/24
                  |
            [onprem-gw] -- on-prem LAN 10.40.0.0/24
```

- Public HTTPS/HTTP DNAT to the app host
- Internet and on-prem LAN cannot reach the DB tier
- App → Postgres 5432 / Redis 6379 only
- DB → public Internet dropped
- On-prem LAN → cloud app HTTPS across both gateways

```sh
gfw check --strict examples/04-cloud-hybrid/cloud-edge.gfw
gfw check --strict examples/04-cloud-hybrid/onprem-gw.gfw
gfw compile --strict --target linux examples/04-cloud-hybrid/cloud-edge.gfw
gfw compile --strict --target mikrotik examples/04-cloud-hybrid/onprem-gw.gfw
gfw explain examples/04-cloud-hybrid/cloud-edge.gfw --iif wan --src 203.0.113.9 --dst 203.0.113.2 --proto tcp --dport 443
gfw explain examples/04-cloud-hybrid/onprem-gw.gfw --iif lan --src 10.40.0.20 --dst 10.50.10.20 --proto tcp --dport 443
```

## Live labs

[`test/vm/README.md`](../test/vm/README.md) boots these topologies as
QEMU guests (Linux nftables and MikroTik CHR v7) and runs packet probes.

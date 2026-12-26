# gfw

Policy compiler for a combined **router + firewall**, dual-stack
(**IPv4 and IPv6**). Source language: Mignis-derived `.gfw` (v2).
Targets: Linux `nftables` + `iproute2`, and MikroTik RouterOS v7.

Status: **Branch 5 — example policies and multi-VM labs**. `gfw check`, `explain`,
`learn`, `compile`, and Linux `apply` are implemented. Progressive policies:
[`examples/`](examples/README.md). VM harness:
[`test/vm/README.md`](test/vm/README.md). Design docs: [`docs/`](docs/README.md).

```
go build -o gfw ./cmd/gfw
./gfw learn
./gfw check testdata/v2/dualstack.gfw
./gfw check --strict examples/01-home-lab/home-router.gfw
./gfw explain testdata/v2/minimal.gfw --src 10.0.0.20 --dst 1.1.1.1 --proto tcp --dport 443 --iif lan
```

## Docs

- Map and reading order: [`docs/README.md`](docs/README.md)
- Agent guide: [`CLAUDE.md`](CLAUDE.md) (also [`AGENTS.md`](AGENTS.md))
- Session handoff: [`agents/HANDOFF.md`](agents/HANDOFF.md)

## Original Mignis

One desired outcome is simpler policy than native firewall syntax. In a
real-world university deployment:

- Original iptables rules: 610 lines
- Mignis: 141 lines
- Generated iptables: 472

gfw v2 keeps that declarative core and adds routing, VLANs, IPv6, and a
second target (RouterOS v7).

## License

Apache License 2.0. See [`LICENSE`](LICENSE).

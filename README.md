# gfw

Policy compiler for a combined **router + firewall**, dual-stack
(**IPv4 and IPv6**). Source language: Mignis-derived `.gfw` (v2).
Targets: Linux `nftables` + `iproute2`, and MikroTik RouterOS v7.

Status: **Branch 1 — design baseline**. Architecture, ADRs, requirements,
diagrams, and the test plan live in [`docs/`](docs/README.md). The Go
compiler lands on the next stacked branch.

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

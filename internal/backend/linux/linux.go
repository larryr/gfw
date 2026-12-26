// Package linux lowers IR to nftables + iproute2 artifacts.
package linux

import (
	"larryr/gfw/internal/backend"
	"larryr/gfw/internal/diag"
	"larryr/gfw/internal/ir"
)

// Target implements backend.Target for Linux nftables + iproute2.
type Target struct{}

func (Target) Name() string { return "linux" }

// Lower emits gfw.nft, gfw.ip, gfw.sysctl, and apply/rollback wrappers.
func (Target) Lower(p *ir.Policy) ([]backend.Artifact, diag.List) {
	var diags diag.List
	if p == nil {
		return nil, diag.List{diag.Errorf(diag.ETgtBackend, diag.Span{Line: 1, Col: 1}, "nil policy")}
	}
	diags = append(diags, checkCaps(p)...)
	if diags.HasErrors() {
		return nil, diags
	}
	nft := emitNFT(p)
	ipb := emitIP(p)
	sys := emitSysctl(p)
	apply := emitApply()
	roll := emitRollback()
	return []backend.Artifact{
		{Name: "gfw.nft", Content: []byte(nft)},
		{Name: "gfw.ip", Content: []byte(ipb)},
		{Name: "gfw.sysctl", Content: []byte(sys)},
		{Name: "gfw.apply.sh", Content: []byte(apply)},
		{Name: "gfw.rollback.sh", Content: []byte(roll)},
	}, diags
}

func checkCaps(p *ir.Policy) diag.List {
	var diags diag.List
	for _, r := range p.Rules {
		if backend.IsIPv6NAT(r) && !backend.LinuxIPv6NAT() {
			diags = append(diags, diag.Errorf(diag.ETgtUnsup, diag.Span{File: r.File, Line: r.Line, Col: r.Col},
				"IPv6 NAT/NPTv6/masquerade is not supported on linux (feature matrix: no)").
				WithHint("restrict the NAT rule to IPv4, or wait until IPv6 NAT is proven"))
		}
	}
	return diags
}

func emitApply() string {
	return `#!/bin/sh
# gfw Linux apply wrapper. nft -f is atomic; ip/sysctl are best-effort.
# Requires: nft, ip, sysctl. Run as root on the target host.
set -eu
DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
PREV_NFT="$DIR/gfw.nft.prev"
PREV_IP="$DIR/gfw.ip.prev"

if ! command -v nft >/dev/null 2>&1; then
  echo "nft not found" >&2
  exit 5
fi
if ! command -v ip >/dev/null 2>&1; then
  echo "ip not found" >&2
  exit 5
fi

# Save previous gfw-owned nft tables (ignore missing).
{
  nft list table inet gfw_filter 2>/dev/null || true
  nft list table ip gfw_nat 2>/dev/null || true
  nft list table ip6 gfw_nat 2>/dev/null || true
} > "$PREV_NFT"

# Save a snapshot of addresses and routes for rollback guidance.
{
  ip -4 addr show
  ip -6 addr show
  ip -4 route show
  ip -6 route show
} > "$PREV_IP"

if command -v sysctl >/dev/null 2>&1; then
  sysctl -p "$DIR/gfw.sysctl"
fi
# ip -batch treats each line as an OBJECT; a leading -6 is rejected.
# Apply link/IPv4 lines with ip -batch, then IPv6 lines with ip -6 -batch.
grep -v '^[[:space:]]*-6[[:space:]]' "$DIR/gfw.ip" > "$DIR/gfw.ip.batch4"
ip -batch "$DIR/gfw.ip.batch4"
sed -n 's/^[[:space:]]*-6[[:space:]]\{1,\}//p' "$DIR/gfw.ip" > "$DIR/gfw.ip.batch6"
if [ -s "$DIR/gfw.ip.batch6" ]; then
  ip -6 -batch "$DIR/gfw.ip.batch6"
fi

# Atomic nftables replace of gfw_* tables. Failure leaves previous tables.
if ! nft -f "$DIR/gfw.nft"; then
  echo "nft -f failed; previous gfw tables remain. See $PREV_NFT" >&2
  exit 5
fi
echo "gfw linux apply ok"
`
}

func emitRollback() string {
	return `#!/bin/sh
# gfw Linux rollback helper (best-effort). nft restore is stronger than ip.
set -eu
DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
PREV_NFT="$DIR/gfw.nft.prev"

if [ -s "$PREV_NFT" ]; then
  nft -f "$PREV_NFT" || {
    echo "failed to restore $PREV_NFT" >&2
    exit 5
  }
else
  nft destroy table inet gfw_filter 2>/dev/null || true
  nft destroy table ip gfw_nat 2>/dev/null || true
  nft destroy table ip6 gfw_nat 2>/dev/null || true
fi
echo "gfw linux rollback: nft restored from $PREV_NFT (ip state is best-effort; inspect $DIR/gfw.ip.prev)"
`
}

#!/bin/sh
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

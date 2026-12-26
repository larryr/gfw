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
ip -batch "$DIR/gfw.ip"

# Atomic nftables replace of gfw_* tables. Failure leaves previous tables.
if ! nft -f "$DIR/gfw.nft"; then
  echo "nft -f failed; previous gfw tables remain. See $PREV_NFT" >&2
  exit 5
fi
echo "gfw linux apply ok"

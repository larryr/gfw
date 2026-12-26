#!/bin/sh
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

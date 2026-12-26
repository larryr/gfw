#!/bin/sh
# Fetch and checksum the pinned Linux cloud image and MikroTik CHR v7 disk.
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
CACHE=${GFW_VM_CACHE:-"$ROOT/.cache/vm"}
LOCK="$ROOT/testdata/vm/images.lock"
mkdir -p "$CACHE"

fetch_one() {
  name=$1
  line=$(grep -E "^${name} " "$LOCK")
  # shellcheck disable=SC2086
  set -- $line
  version=$2
  sha=$3
  url=$4
  file=$5
  dest="$CACHE/$file"
  if [ -f "$dest" ] && echo "$sha  $dest" | sha256sum -c - >/dev/null 2>&1; then
    echo "$name $version: cached $dest"
  else
    echo "$name $version: fetching $url"
    curl -fL --retry 3 -o "$dest.part" "$url"
    echo "$sha  $dest.part" | sha256sum -c -
    mv "$dest.part" "$dest"
  fi
  if [ $# -ge 7 ]; then
    inner_sha=$6
    inner=$7
    inner_dest="$CACHE/$inner"
    if [ ! -f "$inner_dest" ] || ! echo "$inner_sha  $inner_dest" | sha256sum -c - >/dev/null 2>&1; then
      unzip -o -d "$CACHE" "$dest" "$inner"
      echo "$inner_sha  $inner_dest" | sha256sum -c -
    fi
    echo "$name inner: $inner_dest"
  fi
}

fetch_one linux
fetch_one chr
echo "images ready in $CACHE"

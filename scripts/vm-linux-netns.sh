#!/bin/sh
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"
exec go test -tags=vm -timeout 10m -count=1 ./internal/vm -run 'TestLinuxNetnsPacketLab|TestP08LockoutRefused' -v

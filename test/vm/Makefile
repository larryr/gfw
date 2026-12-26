# VM / netns labs. Default Go tests stay untagged and fast.

GO ?= go
TIMEOUT ?= 45m

.PHONY: test netns qemu qemu-linux qemu-chr fetch

test:
	$(GO) test ./internal/vm

fetch:
	../../scripts/vm-fetch-images.sh

netns:
	$(GO) test -tags=vm -timeout 10m -count=1 ./internal/vm -run 'TestLinuxNetnsPacketLab|TestP08LockoutRefused'

qemu-linux:
	$(GO) test -tags=vm -timeout 30m -count=1 ./internal/vm -run TestLinuxQEMUPacketLab

qemu-chr:
	$(GO) test -tags=vm -timeout 30m -count=1 ./internal/vm -run TestMikroTikCHRPacketLab

qemu:
	$(GO) test -tags=vm -timeout $(TIMEOUT) -count=1 ./internal/vm

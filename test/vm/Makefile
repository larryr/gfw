# VM / netns labs. Default Go tests stay untagged and fast.

GO ?= go
TIMEOUT ?= 90m

.PHONY: test netns qemu qemu-linux qemu-chr scenario-a scenario-b scenario-c fetch

test:
	$(GO) test ./internal/vm ./examples

fetch:
	../../scripts/vm-fetch-images.sh

netns:
	$(GO) test -tags=vm -timeout 10m -count=1 ./internal/vm -run 'TestLinuxNetnsPacketLab|TestP08LockoutRefused'

qemu-linux:
	$(GO) test -tags=vm -timeout 30m -count=1 ./internal/vm -run TestLinuxQEMUPacketLab

qemu-chr:
	$(GO) test -tags=vm -timeout 30m -count=1 ./internal/vm -run TestMikroTikCHRPacketLab

scenario-a:
	$(GO) test -tags=vm -timeout 45m -count=1 ./internal/vm -run 'TestScenarioAHomeLinux|TestScenarioAHomeCHR'

scenario-b:
	$(GO) test -tags=vm -timeout 45m -count=1 ./internal/vm -run TestScenarioBMultiBranch

scenario-c:
	$(GO) test -tags=vm -timeout 45m -count=1 ./internal/vm -run TestScenarioCCloudHybrid

qemu:
	$(GO) test -tags=vm -timeout $(TIMEOUT) -count=1 ./internal/vm

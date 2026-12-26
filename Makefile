.PHONY: test vet fmt test-vm test-netns

fmt:
	gofmt -l .

vet:
	go vet ./...

test:
	go test -race ./...

test-netns:
	go test -tags=vm -timeout 10m -count=1 ./internal/vm -run 'TestLinuxNetnsPacketLab|TestP08LockoutRefused'

test-vm:
	go test -tags=vm -timeout 90m -count=1 ./internal/vm

test-examples:
	go test ./examples

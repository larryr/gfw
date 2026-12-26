// Package vm is the Branch 4 QEMU / netns verification harness.
//
// Host-side unit tests in this package stay untagged so `go test ./...`
// remains fast. Packet labs live in *_e2e_test.go behind `vm || qemu`.
package vm

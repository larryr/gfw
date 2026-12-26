package vm

import (
	"strings"
	"testing"
)

func TestSplitIPBatch(t *testing.T) {
	src := `# hdr
link set eth0 up
addr replace 203.0.113.2/24 dev eth0
-6 addr replace 2001:db8:1::2/64 dev eth0
-6 route replace ::/0 via 2001:db8:1::1 dev eth0
`
	v4, v6 := SplitIPBatch(src)
	if strings.Contains(v4, "-6 ") {
		t.Fatalf("v4 still has -6:\n%s", v4)
	}
	if !strings.Contains(v4, "link set eth0 up") {
		t.Fatal("missing link")
	}
	if !strings.Contains(v6, "addr replace 2001:db8:1::2/64 dev eth0") {
		t.Fatalf("v6:\n%s", v6)
	}
	if strings.Contains(v6, "-6") {
		t.Fatal("v6 lines must drop the -6 prefix")
	}
}

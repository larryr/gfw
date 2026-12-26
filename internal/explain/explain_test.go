package explain

import (
	"testing"

	"larryr/gfw/internal/ir"
	"larryr/gfw/internal/sema"
	"larryr/gfw/internal/syntax"
)

func policy(t *testing.T, src string) *ir.Policy {
	t.Helper()
	f, d := syntax.ParseSource("t.gfw", src, ".")
	if d.HasErrors() {
		t.Fatal(d)
	}
	r := sema.Analyze(f)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	return r.Policy
}

func TestDenyBeatsAllowRegardlessOfOrder(t *testing.T) {
	src := `
interfaces { lan eth0 10.0.0.0/24
wan eth1 203.0.113.2/24 }
aliases { evil 10.0.0.66 }
firewall {
  lan > wan
  * / evil
}
`
	p := policy(t, src)
	pkt, _ := ParseSpec(Spec{Family: "inet", IIF: "lan", Src: "10.0.0.66", Dst: "1.1.1.1", Proto: "tcp", DPort: 80, CTState: "new"})
	tr := Run(p, pkt)
	if tr.Verdict != "drop" {
		t.Fatalf("deny should win, got %s steps=%v", tr.Verdict, tr.Steps)
	}

	src2 := `
interfaces { lan eth0 10.0.0.0/24
wan eth1 203.0.113.2/24 }
aliases { evil 10.0.0.66 }
firewall {
  * / evil
  lan > wan
}
`
	p2 := policy(t, src2)
	tr2 := Run(p2, pkt)
	if tr2.Verdict != "drop" {
		t.Fatalf("order independence failed: %s", tr2.Verdict)
	}
}

func TestEstablishedAccepted(t *testing.T) {
	p := policy(t, `
options { established yes }
interfaces { lan eth0 10.0.0.0/24 }
firewall { }
defaults { * / * }
`)
	pkt, _ := ParseSpec(Spec{Src: "1.1.1.1", Dst: "10.0.0.1", Proto: "tcp", DPort: 22, CTState: "established"})
	tr := Run(p, pkt)
	if tr.Verdict != "accept" {
		t.Fatalf("established should accept, got %s", tr.Verdict)
	}
}

func TestLocalIsInput(t *testing.T) {
	p := policy(t, `
interfaces { lan eth0 10.0.0.1/24 }
firewall { * > local:22 tcp }
`)
	pkt, _ := ParseSpec(Spec{Src: "10.0.0.9", Dst: "10.0.0.1", Proto: "tcp", DPort: 22})
	tr := Run(p, pkt)
	if tr.Path != "input" {
		t.Fatalf("path %s", tr.Path)
	}
	if tr.Verdict != "accept" {
		t.Fatalf("verdict %s", tr.Verdict)
	}
}

func TestDNATThenFilter(t *testing.T) {
	p := policy(t, `
interfaces {
  wan eth0 203.0.113.2/24
  lan eth1 10.0.10.1/24
}
aliases { mypc 10.0.10.20 }
firewall {
  wan > [wan:443] mypc:443 tcp
  wan > mypc:443 tcp
}
`)
	pkt, _ := ParseSpec(Spec{IIF: "wan", Src: "198.51.100.9", Dst: "203.0.113.2", Proto: "tcp", DPort: 443})
	tr := Run(p, pkt)
	if tr.DNAT == nil {
		t.Fatalf("expected DNAT, steps=%v", tr.Steps)
	}
	if tr.DNAT.Addr != "10.0.10.20" {
		t.Fatalf("DNAT target %s, want 10.0.10.20", tr.DNAT.Addr)
	}
	if tr.Verdict != "accept" {
		t.Fatalf("post-DNAT verdict %s path %s steps=%v", tr.Verdict, tr.Path, tr.Steps)
	}
	if tr.Path != "forward" {
		t.Fatalf("post-DNAT path %s, want forward", tr.Path)
	}
}

func FuzzExplain(f *testing.F) {
	f.Add("10.0.0.2", "1.1.1.1", 80)
	f.Fuzz(func(t *testing.T, src, dst string, dport int) {
		p := &ir.Policy{Options: ir.Options{Established: true}, Defaults: ir.Defaults{}}
		pkt, diags := ParseSpec(Spec{Src: src, Dst: dst, DPort: dport, Proto: "tcp"})
		if diags.HasErrors() {
			return
		}
		_ = Run(p, pkt)
	})
}

package syntax

import (
	"testing"
)

func TestLexIPv4IPv6AndKeywords(t *testing.T) {
	src := "lan eth1 vlan 10 10.0.10.1/24 2001:db8:10::1/64\n[2001:db8::1]:443 tcp\n"
	toks, diags := LexAll("t.gfw", src)
	if len(diags) != 0 {
		t.Fatalf("diags: %v", diags)
	}
	var kinds []Kind
	for _, tok := range toks {
		if tok.Kind == Newline || tok.Kind == EOF || tok.Kind == Comment {
			continue
		}
		kinds = append(kinds, tok.Kind)
	}
	want := []Kind{Ident, Ident, KwVLAN, Int, IPv4, Drop, Int, IPv6, Drop, Int, LBrack, IPv6, RBrack, Colon, Int, KwTCP}
	if len(kinds) != len(want) {
		t.Fatalf("got %v want %v", kinds, want)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("tok %d: got %s want %s (all %v)", i, kinds[i], want[i], kinds)
		}
	}
}

func TestLexSpans(t *testing.T) {
	toks, _ := LexAll("p.gfw", "options {\n")
	if toks[0].Pos.Line != 1 || toks[0].Pos.Col != 1 || toks[0].Pos.File != "p.gfw" {
		t.Fatalf("span %+v", toks[0].Pos)
	}
}

func TestLex2020Pipe(t *testing.T) {
	_, diags := LexAll("p.gfw", "local > local | -m cpu\n")
	if len(diags) == 0 {
		t.Fatal("expected migrate diagnostic")
	}
}

func FuzzLex(f *testing.F) {
	f.Add("interfaces { lan eth0 10.0.0.1/24 }\n")
	f.Add("firewall { lan [.] > wan }\n")
	f.Add("[2001:db8::1]:443")
	f.Fuzz(func(t *testing.T, src string) {
		toks, _ := LexAll("fuzz.gfw", src)
		if len(toks) == 0 || toks[len(toks)-1].Kind != EOF {
			t.Fatal("lexer must end with EOF")
		}
	})
}

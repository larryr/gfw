package syntax

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseMinimal(t *testing.T) {
	src := `
options { established yes }
interfaces { lan eth0 10.0.0.1/24 }
aliases { mypc 10.0.0.2 }
firewall { lan > mypc }
`
	f, diags := ParseSource("min.gfw", src, ".")
	if diags.HasErrors() {
		t.Fatalf("errors: %v", diags)
	}
	if f.Ifaces == nil || len(f.Ifaces.Items) != 1 {
		t.Fatal("expected interfaces")
	}
	if len(f.FlattenRules()) != 1 {
		t.Fatal("expected one rule")
	}
}

func TestParseEmpty(t *testing.T) {
	_, diags := ParseSource("e.gfw", "", ".")
	if !diags.HasErrors() {
		t.Fatal("empty file should error")
	}
}

func TestParseIPv6PortBrackets(t *testing.T) {
	src := `
interfaces { wan eth0 2001:db8::1/64 }
firewall { wan > [2001:db8::2]:443 tcp }
`
	f, diags := ParseSource("v6.gfw", src, ".")
	if diags.HasErrors() {
		t.Fatalf("%v", diags)
	}
	st := f.FlattenRules()[0]
	if st.Dst.Ports.Any || len(st.Dst.Ports.Items) == 0 || st.Dst.Ports.Items[0].Lo != 443 {
		t.Fatalf("port not parsed: %+v", st.Dst)
	}
}

func TestParseBracketWithoutPort(t *testing.T) {
	src := `
interfaces { wan eth0 2001:db8::1/64 }
firewall { wan > [2001:db8::2] tcp }
`
	_, diags := ParseSource("v6.gfw", src, ".")
	if !diags.HasErrors() {
		t.Fatal("expected E-SYN-V6PORT")
	}
}

func TestParseIncludeQuoted(t *testing.T) {
	dir := t.TempDir()
	frag := filepath.Join(dir, "frag.gfw")
	main := filepath.Join(dir, "main.gfw")
	if err := os.WriteFile(frag, []byte("interfaces { lan eth0 10.0.0.1/24 }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(main, []byte("@include \"frag.gfw\"\nfirewall { lan > * }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	f, diags := ParseFile(main)
	if diags.HasErrors() {
		t.Fatalf("%v", diags)
	}
	if f.Ifaces == nil {
		t.Fatal("include did not merge interfaces")
	}
}

func TestParseIncludeCycle(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.gfw")
	b := filepath.Join(dir, "b.gfw")
	_ = os.WriteFile(a, []byte("@include \"b.gfw\"\n"), 0644)
	_ = os.WriteFile(b, []byte("@include \"a.gfw\"\n"), 0644)
	_, diags := ParseFile(a)
	if !diags.HasErrors() {
		t.Fatal("expected cycle error")
	}
}

func TestParseIncludeAbsolute(t *testing.T) {
	_, diags := ParseSource("a.gfw", "@include \"/etc/passwd\"\n", ".")
	if !diags.HasErrors() {
		t.Fatal("absolute include must fail")
	}
}

func TestParseNestedSequence(t *testing.T) {
	src := "firewall {\n { { lan > * } }\n}\ninterfaces { lan eth0 10.0.0.1/24 }\n"
	_, diags := ParseSource("s.gfw", src, ".")
	if !diags.HasErrors() {
		t.Fatal("nested sequence should error")
	}
}

func TestParseUntaggedNative(t *testing.T) {
	src := "native {\n -A INPUT -j ACCEPT\n}\n"
	_, diags := ParseSource("n.gfw", src, ".")
	if !diags.HasErrors() {
		t.Fatal("untagged native should error")
	}
}

func TestParseCommentsAndSections(t *testing.T) {
	src := `
# comment
interfaces {
    wan eth0 203.0.113.2/24 2001:db8:1::2/64
    lan eth1 vlan 10 10.0.10.1/24
}
routes {
    default via 203.0.113.1 dev wan
    default6 via 2001:db8:1::1
}
firewall {
    lan [.] > wan
    lan <> wan
    * / wan
    * // wan
}
defaults { * / * }
native linux { add rule inet filter input tcp dport 9 accept }
`
	f, diags := ParseSource("all.gfw", src, ".")
	if diags.HasErrors() {
		t.Fatalf("%v", diags)
	}
	if f.Routes == nil || len(f.Routes.Items) != 2 {
		t.Fatal("routes")
	}
	if len(f.FlattenRules()) != 4 {
		t.Fatalf("ops: %d", len(f.FlattenRules()))
	}
}

func FuzzParse(f *testing.F) {
	f.Add("interfaces { lan eth0 10.0.0.1/24 }\nfirewall { lan > * }\n")
	f.Add("@include \"x.gfw\"\n")
	f.Add("native linux { foo }\n")
	f.Fuzz(func(t *testing.T, src string) {
		_, _ = ParseSource("fuzz.gfw", src, ".")
	})
}

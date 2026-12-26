package learn

import (
	"strings"
	"testing"

	"larryr/gfw/internal/check"
	"larryr/gfw/internal/sema"
	"larryr/gfw/internal/syntax"
)

func TestTopicsAndGrammar(t *testing.T) {
	list := ListText()
	for _, name := range []string{"grammar", "idioms", "examples", "targets", "linux", "routeros", "diagnostics", "schema", "migrate", "exit-codes"} {
		if !strings.Contains(list, name) {
			t.Fatalf("missing topic %s", name)
		}
		text, err := Text(name)
		if err != nil || text == "" {
			t.Fatalf("topic %s: %v", name, err)
		}
		if _, err := JSON(name); err != nil {
			t.Fatal(err)
		}
	}
	g, _ := Text("grammar")
	for _, prod := range []string{"policy", "include", "options_sec", "interfaces_sec", "aliases_sec", "firewall_sec", "routes_sec", "defaults_sec", "native_sec", "endpoint"} {
		if !strings.Contains(g, prod) {
			t.Fatalf("grammar missing production %s", prod)
		}
	}
}

func TestExamplesCheckClean(t *testing.T) {
	for _, name := range ExampleNames() {
		src, err := Example(name)
		if err != nil {
			t.Fatal(err)
		}
		f, diags := syntax.ParseSource(name, src, ".")
		if diags.HasErrors() {
			t.Fatalf("%s parse %v", name, diags)
		}
		r := sema.Analyze(f)
		if r.Diags.HasErrors() {
			t.Fatalf("%s sema %v", name, r.Diags)
		}
		chk := check.Run(r.Policy)
		if chk.HasErrors() {
			t.Fatalf("%s check %v", name, chk)
		}
	}
}

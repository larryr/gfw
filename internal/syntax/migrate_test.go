package syntax

import (
	"os"
	"path/filepath"
	"testing"
)

func Test2020FixturesRejectedOrHinted(t *testing.T) {
	root := filepath.Join("..", "..", "test", "samp")
	ents, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range ents {
		if filepath.Ext(e.Name()) != ".gfw" {
			continue
		}
		n++
		path := filepath.Join(root, e.Name())
		_, diags := ParseFile(path)
		// ex_included.gfw is already a valid v2 include fragment (spec 02).
		if e.Name() == "ex_included.gfw" {
			if diags.HasErrors() {
				t.Errorf("%s: expected fragment to parse, got %v", e.Name(), diags)
			}
			continue
		}
		if !diags.HasErrors() {
			t.Errorf("%s: 2020 fixture parsed as v2 without error; expected migrate diagnostic", e.Name())
			continue
		}
		hinted := false
		for _, d := range diags {
			if d.Code == "E-SYN-2020" || d.Code == "E-SYN-NATIVE" || d.Code == "E-SYN-INCLUDE" || d.Code == "E-SYN-EMPTY" || d.Hint != "" {
				hinted = true
			}
		}
		if !hinted {
			t.Errorf("%s: errors without migrate hint: %v", e.Name(), diags)
		}
	}
	if n != 18 {
		t.Fatalf("expected 18 fixtures, got %d", n)
	}
}

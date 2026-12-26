package diag

import (
	"strings"
	"testing"
)

func TestFormatTextIncludesCodeAndSpan(t *testing.T) {
	d := Errorf(ESemName, Span{File: "p.gfw", Line: 3, Col: 5}, "unknown %q", "wlan")
	got := FormatText(List{d}, false)
	for _, want := range []string{"p.gfw:3:5", "E-SEM-NAME", "wlan"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %q", want, got)
		}
	}
}

func TestPromoteAndSplit(t *testing.T) {
	list := List{
		Errorf(ESemName, Span{}, "e"),
		Warnf(WSemShadow, Span{}, "w"),
	}
	if !list.HasErrors() {
		t.Fatal("expected error")
	}
	if len(list.Warnings()) != 1 {
		t.Fatal("expected one warning")
	}
	prom := list.PromoteWarnings()
	if len(prom.Errors()) != 2 {
		t.Fatalf("strict should promote, got %d errors", len(prom.Errors()))
	}
}

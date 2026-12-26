package vm

import "testing"

func TestCasesCoverSpec(t *testing.T) {
	got := map[string]bool{}
	for _, c := range Cases() {
		got[c.ID] = true
	}
	for _, id := range []string{"P-01", "P-02", "P-03", "P-04", "P-05", "P-06", "P-07", "P-08", "P-09", "P-10"} {
		if !got[id] {
			t.Fatalf("missing %s", id)
		}
	}
}

func TestCasesForCHROmitsP10(t *testing.T) {
	for _, c := range CasesFor("chr") {
		if c.ID == "P-10" {
			t.Fatal("P-10 is Linux nft rollback")
		}
	}
	found := false
	for _, c := range CasesFor("linux") {
		if c.ID == "P-10" {
			found = true
		}
	}
	if !found {
		t.Fatal("linux missing P-10")
	}
}

func TestP08NeedsNoVM(t *testing.T) {
	for _, c := range Cases() {
		if c.ID == "P-08" && (c.NeedsVM || c.NeedsNet) {
			t.Fatal("P-08 is compile-time lockout")
		}
	}
}

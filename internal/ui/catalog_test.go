package ui

import "testing"

func TestSections(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range Sections() {
		if s.Name == "" {
			t.Fatal("empty section")
		}
		for _, id := range s.IDs {
			if seen[id] {
				t.Fatalf("duplicate %s", id)
			}
			seen[id] = true
		}
	}
	if len(seen) != 70 {
		t.Fatalf("coverage %d", len(seen))
	}
}

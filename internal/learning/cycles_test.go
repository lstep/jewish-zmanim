package learning

import (
	"testing"
	"time"
)

// TestCycleRegistryConsistency pins the registry invariants: CycleIDs
// has no duplicates, ForDateIL only emits registered ids, and the two
// Talmud cycles (adapted from internal/observance) are actually
// produced — the drift this table exists to prevent.
func TestCycleRegistryConsistency(t *testing.T) {
	ids := CycleIDs()
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			t.Errorf("duplicate cycle id %q", id)
		}
		seen[id] = true
	}
	if len(ids) != 21 {
		t.Errorf("CycleIDs has %d entries, want 21", len(ids))
	}

	tm, err := time.Parse("2006-01-02", "2026-11-14")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, r := range ForDateIL(tm, false) {
		if !seen[r.Cycle] {
			t.Errorf("ForDateIL emitted unregistered cycle %q", r.Cycle)
		}
		got[r.Cycle] = true
	}
	for _, id := range []string{"daf-yomi", "daf-weekly"} {
		if !got[id] {
			t.Errorf("ForDateIL missing %q on 2026-11-14", id)
		}
	}
}

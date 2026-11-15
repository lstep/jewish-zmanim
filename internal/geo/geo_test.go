package geo

import (
	"strings"
	"testing"
)

func TestLookupBasic(t *testing.T) {
	c, notice, err := Lookup("Paris")
	if err != nil {
		t.Fatalf("Lookup(Paris): %v", err)
	}
	if c.CC != "FR" {
		t.Fatalf("Paris resolved to %s,%s want FR", c.Name, c.CC)
	}
	if notice == "" {
		t.Fatal("expected disambiguation notice for Paris")
	}
	if c.TZ != "Europe/Paris" {
		t.Fatalf("tz = %q", c.TZ)
	}
}

func TestLookupCaseInsensitive(t *testing.T) {
	for _, q := range []string{"paris", "PARIS", "  Paris  "} {
		c, _, err := Lookup(q)
		if err != nil || c.CC != "FR" {
			t.Fatalf("Lookup(%q) = %v, %v", q, c.CC, err)
		}
	}
}

func TestLookupCountryQualifier(t *testing.T) {
	for _, q := range []string{"Paris, US", "Paris, France", "Cambridge, GB"} {
		c, _, err := Lookup(q)
		if err != nil {
			t.Fatalf("Lookup(%q): %v", q, err)
		}
		if q == "Paris, US" && c.CC != "US" {
			t.Fatalf("Paris,US -> %s", c.CC)
		}
		if q == "Cambridge, GB" && c.CC != "GB" {
			t.Fatalf("Cambridge,GB -> %s", c.CC)
		}
	}
}

func TestLookupAmbiguous(t *testing.T) {
	_, _, err := Lookup("Cambridge")
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("Cambridge should be ambiguous, got %v", err)
	}
}

func TestLookupRegionQualifier(t *testing.T) {
	for _, q := range []string{"Lakewood NJ", "Lakewood, NJ", "lakewood nj"} {
		c, _, err := Lookup(q)
		if err != nil {
			t.Fatalf("Lookup(%q): %v", q, err)
		}
		if c.Region != "NJ" || c.CC != "US" {
			t.Fatalf("Lookup(%q) = %+v, want NJ/US", q, c)
		}
	}
	// Plain "Lakewood" stays ambiguous but the error suggests the region.
	_, _, err := Lookup("Lakewood")
	if err == nil || !strings.Contains(err.Error(), "Lakewood NJ") {
		t.Fatalf("Lakewood ambiguity should suggest region, got %v", err)
	}
}

func TestLookupUnknown(t *testing.T) {
	_, _, err := Lookup("Xqzv Nonexistentville")
	if err == nil {
		t.Fatal("expected error for unknown city")
	}
}

func TestLookupAliases(t *testing.T) {
	for _, q := range []string{"Tzfat", "Safed", "NYC", "Kiryas Joel", "Monsey", "Stamford Hill", "Golders Green", "Beitar Illit", "New Square"} {
		c, _, err := Lookup(q)
		if err != nil {
			t.Errorf("Lookup(%q): %v", q, err)
			continue
		}
		if c.Lat == 0 && c.Lon == 0 {
			t.Errorf("Lookup(%q) returned zero coords: %+v", q, c)
		}
	}
}

func TestEveryAliasTargetResolves(t *testing.T) {
	for alias, target := range aliases {
		if _, _, err := Lookup(target); err != nil {
			t.Errorf("alias %q -> %q does not resolve: %v", alias, target, err)
		}
	}
}

func TestSearch(t *testing.T) {
	res := Search("lakewood", 10)
	if len(res) == 0 {
		t.Fatal("Search(lakewood) empty")
	}
	if len(Search("zzz_no_match_zzz", 10)) != 0 {
		t.Fatal("expected empty search")
	}
	if got := Search("paris", 3); len(got) > 3 {
		t.Fatalf("limit not respected: %d", len(got))
	}
}

func TestJerusalemDefault(t *testing.T) {
	c, _, err := Lookup("Jerusalem")
	if err != nil {
		t.Fatal(err)
	}
	if c.TZ != "Asia/Jerusalem" {
		t.Fatalf("tz = %q", c.TZ)
	}
}

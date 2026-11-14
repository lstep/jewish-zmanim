package learning

import (
	"testing"
	"time"
)

func TestYerushalmiYomi(t *testing.T) {
	for _, d := range []struct {
		date   string
		vName  string
		vBlatt int
		sName  string
		sBlatt int
	}{
		{"2024-04-23", "Eruvin", 40, "Maasrot", 5},
		{"2026-11-14", "Sanhedrin", 26, "Ketubot", 10},
	} {
		tm, _ := time.Parse("2006-01-02", d.date)
		v, _ := YerushalmiVilnaFor(tm)
		s, _ := YerushalmiSchottensteinFor(tm)
		if v.Tractate != d.vName || v.Blatt != d.vBlatt || s.Tractate != d.sName || s.Blatt != d.sBlatt {
			t.Errorf("%s: vilna %s %d schot %s %d", d.date, v.Tractate, v.Blatt, s.Tractate, s.Blatt)
		}
	}
}

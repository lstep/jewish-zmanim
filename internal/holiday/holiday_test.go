package holiday

import (
	"testing"

	"github.com/lstep/jewish-zmanim/internal/hebrew"
)

func find(obs []Observance, name string) *Observance {
	for i := range obs {
		if obs[i].Name == name {
			return &obs[i]
		}
	}
	return nil
}

func TestPesach5784(t *testing.T) {
	// Pesach 5784: 15 Nisan = Apr 23 2024; Israel 7 days, diaspora 8.
	il := Days(5784, false)
	di := Days(5784, true)
	p1 := find(il, "Pesach I")
	if p1 == nil || p1.Dates[0] != (hebrew.Date{Year: 5784, Month: 1, Day: 15}) {
		t.Fatalf("Pesach I Israel: %+v", p1)
	}
	if len(p1.Dates) != 1 {
		t.Fatal("each observance should be single-date")
	}
	// count pesach-related entries
	count := func(o []Observance) int {
		n := 0
		for _, x := range o {
			if x.Name == "Pesach I" || x.Name == "Pesach VII" || x.Name == "Chol Hamoed Pesach" {
				n++
			}
		}
		return n
	}
	if count(il) != 7 || count(di) != 8 {
		t.Fatalf("pesach days il=%d di=%d", count(il), count(di))
	}
	// Last day should be YomTov.
	var last *Observance
	for i := range il {
		if il[i].Name == "Pesach VII" {
			last = &il[i]
		}
	}
	if last == nil || last.Kind != YomTov {
		t.Fatal("Pesach VII should be YomTov")
	}
}

func TestSukkotIsraelDiaspora(t *testing.T) {
	il := Days(5784, false)
	di := Days(5784, true)
	if find(il, "Simchat Torah") != nil {
		t.Fatal("Israel should not have separate Simchat Torah")
	}
	if find(di, "Simchat Torah") == nil {
		t.Fatal("diaspora needs Simchat Torah")
	}
	sa := find(il, "Shemini Atzeret / Simchat Torah")
	if sa == nil || sa.Dates[0] != (hebrew.Date{Year: 5784, Month: 7, Day: 22}) {
		t.Fatalf("Israel SA/ST: %+v", sa)
	}
}

func TestFastPostponement(t *testing.T) {
	// 17 Tammuz 5784 = July 21 2024 (Sunday) -> stays.
	// Find a year where a fast hits Shabbat: 10 Tevet 5784?
	// Just verify fastDate logic indirectly: Tisha B'Av never on Shabbat date.
	for y := 5780; y <= 5790; y++ {
		for _, o := range Days(y, false) {
			if o.Kind == Fast && o.Name == "Tisha B'Av" {
				if isShabbatH(o.Dates[0]) {
					t.Fatalf("Tisha B'Av %d on Shabbat", y)
				}
			}
		}
	}
}

package learning

import (
	"testing"
	"time"

	"github.com/lstep/jewish-zmanim/internal/hebrew"
	"github.com/lstep/jewish-zmanim/internal/observance"
)

func mustDate(t *testing.T, s string) time.Time {
	t.Helper()
	tm, err := time.Parse("2006-01-02", s)
	if err != nil {
		t.Fatal(err)
	}
	return tm
}

// Values verified against TorahCalc /api/dailylearning for 2026-11-14.
func TestForDate20261114(t *testing.T) {
	tm := mustDate(t, "2026-11-14")
	got := map[string]string{}
	for _, r := range ForDate(tm) {
		got[r.Cycle] = r.Details
	}
	want := map[string]string{
		"mishna-yomi":  "Oholot 18:4-5",
		"perek-yomi":   "Shekalim 1",
		"nach-yomi":    "Ezekiel 11",
		"daily-psalms": "23-28",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}

func TestDafWeekly(t *testing.T) {
	// TorahCalc 2026-11-14: Daf-a-Week = Nazir 17.
	d := observance.DafWeeklyFor(mustDate(t, "2026-11-14"))
	if d.Tractate != "Nazir" || d.Daf != 17 {
		t.Errorf("DafWeekly = %s %d, want Nazir 17", d.Tractate, d.Daf)
	}
	// Weeks run Sunday-Saturday from the 2005-03-06 epoch; 11-15 and 11-21
	// are in the same week.
	d2 := observance.DafWeeklyFor(mustDate(t, "2026-11-21"))
	d3 := observance.DafWeeklyFor(mustDate(t, "2026-11-15"))
	if d2.Tractate != d3.Tractate || d2.Daf != d3.Daf {
		t.Errorf("DafWeekly not constant within week: %v vs %v", d2, d3)
	}
}

func TestDailyPsalms(t *testing.T) {
	cases := []struct {
		h    hebrew.Date
		want string
	}{
		{hebrew.Date{Year: 5787, Month: 9, Day: 4}, "23-28"}, // 4 Kislev 5787 = 2026-11-14
		{hebrew.Date{Year: 5787, Month: 9, Day: 25}, "119:1-119:96"},
		{hebrew.Date{Year: 5787, Month: 9, Day: 26}, "119:97-119:176"},
		{hebrew.Date{Year: 5787, Month: 9, Day: 30}, "145-150"},
	}
	for _, c := range cases {
		if got := DailyPsalms(c.h); got != c.want {
			t.Errorf("DailyPsalms(%v) = %q, want %q", c.h, got, c.want)
		}
	}
}

func TestCycleEpochs(t *testing.T) {
	// First days of each cycle return their first reading.
	if s, ok := MishnaYomi(mustDate(t, "1947-05-20")); !ok || s != "Berakhot 1:1-2" {
		t.Errorf("MishnaYomi epoch = %q ok=%v", s, ok)
	}
	if s, ok := PerekYomi(mustDate(t, "2002-02-09")); !ok || s != "Berakhot 1" {
		t.Errorf("PerekYomi epoch = %q ok=%v", s, ok)
	}
	if s, ok := NachYomi(mustDate(t, "2007-11-01")); !ok || s != "Joshua 1" {
		t.Errorf("NachYomi epoch = %q ok=%v", s, ok)
	}
	// Before epoch: not ok.
	if _, ok := NachYomi(mustDate(t, "2007-10-31")); ok {
		t.Error("NachYomi before epoch should be false")
	}
}

func TestExtraCycleEpochs(t *testing.T) {
	// Daily Rambam epoch 1984-04-29.
	if s, ok := DailyRambam1(mustDate(t, "1984-04-29")); !ok || s != "Transmission of the Oral Law 1-21" {
		t.Errorf("DailyRambam1 epoch = %q ok=%v", s, ok)
	}
	// 929 epoch 2014-12-21 -> Genesis 1, cycle 1.
	if n, ok := Nine29For(mustDate(t, "2014-12-21")); !ok || n.Book != "Genesis" || n.BookChap != 1 || n.Cycle != 1 {
		t.Errorf("Nine29 epoch = %+v ok=%v", n, ok)
	}
	// 929 skips Friday.
	if _, ok := Nine29For(mustDate(t, "2014-12-26")); ok {
		t.Error("Nine29 should skip Friday 2014-12-26")
	}
	// Dirshu Amud epoch 2023-10-16 -> Berachot 2a.
	if a, ok := DirshuAmudFor(mustDate(t, "2023-10-16")); !ok || a.Tractate != "Berachot" || a.Amud != 2 || a.Side != "a" {
		t.Errorf("DirshuAmud epoch = %+v ok=%v", a, ok)
	}
	// Kitzur: 1 Nisan -> first Nisan entry.
	h := hebrew.Date{Year: 5784, Month: 1, Day: 1}
	if s, ok := KitzurShulchanAruch(h, 'A'); !ok || s == "" {
		t.Errorf("Kitzur 1 Nisan = %q ok=%v", s, ok)
	}
	// Tanya: 19 Kislev -> cycle start (title page region).
	if s, ok := TanyaYomi(hebrew.Date{Year: 5784, Month: 9, Day: 19}); !ok || s == "" {
		t.Errorf("Tanya 19 Kislev 5784 = %q ok=%v", s, ok)
	}
}

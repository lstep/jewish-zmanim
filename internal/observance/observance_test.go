package observance

import (
	"testing"
	"time"

	"github.com/lstep/jewish-zmanim/internal/hebrew"
)

func TestDafYomiEpoch(t *testing.T) {
	// Cycle 14 began Sunday 2020-01-05 = Berachot 2.
	d := DafYomiFor(time.Date(2020, 1, 5, 0, 0, 0, 0, time.UTC))
	if d.Tractate != "Berachot" || d.Daf != 2 || d.Cycle != 14 {
		t.Fatalf("epoch: %+v", d)
	}
	// 2711 days later = cycle 15 Berachot 2 (2027-06-27? verify mod only).
	d2 := dafForAbs(dafEpochAbs + dafCycleLen)
	if d2.Tractate != "Berachot" || d2.Daf != 2 || d2.Cycle != 15 {
		t.Fatalf("cycle wrap: %+v", d2)
	}
	// Known oracle value: 2026-11-13 = Bekhorot 56 (TorahCalc).
	d3 := DafYomiFor(time.Date(2026, 11, 13, 0, 0, 0, 0, time.UTC))
	if d3.Tractate != "Bekhorot" || d3.Daf != 56 {
		t.Fatalf("oracle: %+v", d3)
	}
	// Niddah is last: day 2710.
	d4 := dafForAbs(dafEpochAbs + dafCycleLen - 1)
	if d4.Tractate != "Niddah" {
		t.Fatalf("last day: %+v", d4)
	}
}

func TestParsha5784(t *testing.T) {
	// 5784: RH on Shabbat -> first portion Haazinu (Bereishis cycle starts later).
	sched := WeeklySchedule(5784, true)
	if len(sched) == 0 {
		t.Fatal("empty schedule")
	}
	// First reading Shabbat (8 Tishri) should be Haazinu (index 52).
	var first []int
	for _, s := range sched {
		if s.Parsha != nil {
			first = s.Parsha
			break
		}
	}
	if len(first) == 0 || first[0] != 52 {
		names := ParshaNames(first, false)
		t.Fatalf("first parsha = %v, want Haazinu", names)
	}
	// Vezos Haberachah (53) never appears in weekly schedule.
	for _, s := range sched {
		for _, p := range s.Parsha {
			if p == 53 {
				t.Fatal("Vezos should never be a weekly parsha")
			}
		}
	}
	// 15 Nisan 5784 (Pesach) -> no parsha.
	if p := ParshaFor(hebrew.Date{Year: 5784, Month: 1, Day: 15}, true); p != nil {
		t.Fatalf("Pesach should have no parsha, got %v", p)
	}
	// 29 Tishri 5784 Shabbat -> Vayeilech or Haazinu region.
	p := ParshaFor(hebrew.Date{Year: 5784, Month: 7, Day: 29}, true)
	if p == nil {
		t.Fatal("expected parsha on 29 Tishri")
	}
}

func TestOmerAndShmita(t *testing.T) {
	// 16 Nisan = Omer 1; 5 Sivan = Omer 49; 6 Sivan = 0.
	if n := OmerCount(hebrew.Date{Year: 5784, Month: 1, Day: 16}); n != 1 {
		t.Fatalf("omer1=%d", n)
	}
	if n := OmerCount(hebrew.Date{Year: 5784, Month: 3, Day: 5}); n != 49 {
		t.Fatalf("omer49=%d", n)
	}
	if n := OmerCount(hebrew.Date{Year: 5784, Month: 3, Day: 6}); n != 0 {
		t.Fatalf("after omer=%d", n)
	}
	if !IsShmita(5782) || IsShmita(5784) {
		t.Fatal("shmita check failed (5782 was shmita)")
	}
}

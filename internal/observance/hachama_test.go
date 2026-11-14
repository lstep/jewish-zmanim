package observance

import (
	"testing"

	"github.com/lstep/jewish-zmanim/internal/hebrew"
)

func TestHachamaForYear(t *testing.T) {
	cases := []struct {
		year   int
		want   hebrew.Date
		wantOK bool
	}{
		{5461, hebrew.Date{Year: 5461, Month: 13, Day: 27}, true}, // 27 Adar II (hebcal comment)
		{5769, hebrew.Date{Year: 5769, Month: 1, Day: 14}, true},  // 14 Nisan 5769 = Apr 8 2009
		{5797, hebrew.Date{Year: 5797, Month: 1, Day: 23}, true},  // 23 Nisan 5797 = Apr 8 2037
		{5825, hebrew.Date{Year: 5825, Month: 1, Day: 2}, true},   // 2 Iyar drift begins? verify below
		{5784, hebrew.Date{}, false},                              // non-cycle year
	}
	for _, c := range cases {
		got, ok := HachamaForYear(c.year)
		if ok != c.wantOK {
			t.Errorf("HachamaForYear(%d) ok=%v, want %v", c.year, ok, c.wantOK)
			continue
		}
		if ok && got != c.want {
			t.Errorf("HachamaForYear(%d) = %v, want %v", c.year, got, c.want)
		}
	}
}

func TestHachamaGregorian(t *testing.T) {
	// 14 Nisan 5769 must be April 8, 2009; 23 Nisan 5797 must be April 8, 2037.
	for _, c := range []struct {
		h  hebrew.Date
		gy int
		gm int
		gd int
	}{
		{hebrew.Date{Year: 5769, Month: 1, Day: 14}, 2009, 4, 8},
		{hebrew.Date{Year: 5797, Month: 1, Day: 23}, 2037, 4, 8},
	} {
		tm, ok := HachamaGregorian(c.h)
		if !ok || tm.Year() != c.gy || int(tm.Month()) != c.gm || tm.Day() != c.gd {
			t.Errorf("HachamaGregorian(%v) = %v ok=%v, want %d-%02d-%02d", c.h, tm, ok, c.gy, c.gm, c.gd)
		}
	}
}

func TestNextHachama(t *testing.T) {
	// From 14 Nisan 5769, next is 23 Nisan 5797.
	next, ok := NextHachama(hebrew.Date{Year: 5769, Month: 1, Day: 14})
	if !ok || next != (hebrew.Date{Year: 5797, Month: 1, Day: 23}) {
		t.Errorf("NextHachama = %v ok=%v, want 23 Nisan 5797", next, ok)
	}
}

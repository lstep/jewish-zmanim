package hebrew

import "testing"

func TestLeapYears(t *testing.T) {
	// Leap iff y%19 in {0,3,6,8,11,14,17}.
	for y := 1; y <= 40; y++ {
		r := y % 19
		want := r == 0 || r == 3 || r == 6 || r == 8 || r == 11 || r == 14 || r == 17
		if got := IsLeap(y); got != want {
			t.Errorf("IsLeap(%d)=%v want %v", y, got, want)
		}
	}
}

func TestRoshHashanahAnchors(t *testing.T) {
	// Known Rosh Hashanah Gregorian dates (civil, proleptic Gregorian).
	cases := []struct {
		year       int
		gY, gM, gD int
		weekday    int // 0=Sun..6=Sat
	}{
		{5784, 2023, 9, 16, 6}, // Sat Sep 16 2023 (begins Fri eve)
		{5785, 2024, 10, 3, 4}, // Thu Oct 3 2024
		{5783, 2022, 9, 26, 1}, // Mon Sep 26 2022 (begins eve of Sep 25)
	}
	for _, c := range cases {
		abs := RoshHashanah(c.year)
		g, ok := func() (GregorianDate, bool) {
			abs2, _ := ToAbsolute(Date{Year: c.year, Month: 7, Day: 1})
			if abs2 != abs {
				t.Errorf("ToAbsolute RH %d mismatch", c.year)
			}
			y, m, d := jdnToGregorian(JDN(abs))
			return GregorianDate{y, m, d}, true
		}()
		if !ok {
			t.Fatal("convert fail")
		}
		if g.Year != c.gY || g.Month != c.gM || g.Day != c.gD {
			t.Errorf("RH %d: got %v-%v-%v want %d-%d-%d", c.year, g.Year, g.Month, g.Day, c.gY, c.gM, c.gD)
		}
		if w := Weekday(abs); w != c.weekday {
			t.Errorf("RH %d weekday=%d want %d", c.year, w, c.weekday)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	// Every Hebrew date in years 5780..5790 must round-trip to absolute
	// and back identically, and consecutive absolutes must give valid dates.
	for y := 5780; y <= 5790; y++ {
		l := monthLengths(y)
		for idx := 0; idx < yearMonths(y); idx++ {
			m := monthOfIndex(y, idx)
			for d := 1; d <= l[idx]; d++ {
				abs, ok := ToAbsolute(Date{y, m, d})
				if !ok {
					t.Fatalf("ToAbsolute(%d %d %d) invalid", y, m, d)
				}
				back := FromAbsolute(abs)
				if back != (Date{y, m, d}) {
					t.Fatalf("roundtrip %d %d %d -> %v", y, m, d, back)
				}
			}
		}
	}
}

func TestGregorianConversion(t *testing.T) {
	// 15 Nisan 5784 = Apr 23 2024 (first day of Pesach).
	h := Date{5784, 1, 15}
	g, ok := HebrewToGregorian(h)
	if !ok || g.Year != 2024 || g.Month != 4 || g.Day != 23 {
		t.Fatalf("15 Nisan 5784 -> %+v ok=%v, want 2024-4-23", g, ok)
	}
	back := GregorianToHebrew(GregorianDate{2024, 4, 23})
	if back != h {
		t.Fatalf("back-convert got %v want %v", back, h)
	}
	// 1 Nisan 5784 = Apr 9 2024.
	g0, _ := HebrewToGregorian(Date{5784, 1, 1})
	if g0.Year != 2024 || g0.Month != 4 || g0.Day != 9 {
		t.Fatalf("1 Nisan 5784 -> %+v want 2024-4-9", g0)
	}
	// 15 Tishri 5785 = Sep 29 2025? Tishri1 5785 = Oct 3 2024; 15 Tishri = Oct 17 2024.
	g2, _ := HebrewToGregorian(Date{5785, 7, 15})
	if g2.Year != 2024 || g2.Month != 10 || g2.Day != 17 {
		t.Fatalf("15 Tishri 5785 -> %+v want 2024-10-17", g2)
	}
	// Year length: RH 5784 (leap) Sep16 2023 -> RH 5785 Oct3 2024 = 382+? leap must be 383/384/385.
	if d := daysInYear(5784); d < 383 || d > 385 {
		t.Fatalf("5784 days=%d", d)
	}
	if d := daysInYear(5785); d < 353 || d > 355 {
		t.Fatalf("5785 days=%d", d)
	}
}

func TestJDNGregorian(t *testing.T) {
	// JDN 2451545 = 2000-01-01 Gregorian (Saturday).
	if j := GregorianToJDN(2000, 1, 1); j != 2451545 {
		t.Fatalf("JDN(2000-1-1)=%d want 2451545", j)
	}
	y, m, d := jdnToGregorian(2451545)
	if y != 2000 || m != 1 || d != 1 {
		t.Fatalf("got %d-%d-%d", y, m, d)
	}
	// JDN 2299160 = Oct 14 1582 Gregorian = Oct 4 1582 Julian (transition).
	y, m, d = jdnToGregorian(2299160)
	if y != 1582 || m != 10 || d != 14 {
		t.Fatalf("greg 1582: %d-%d-%d", y, m, d)
	}
	y, m, d = jdnToJulian(2299160)
	if y != 1582 || m != 10 || d != 4 {
		t.Fatalf("julian 1582: %d-%d-%d", y, m, d)
	}
}

package observance

import (
	"time"

	"github.com/lstep/jewish-zmanim/internal/hebrew"
)

// Birkat HaChama falls once every 28 years, when the vernal equinox returns
// to the same point in the weekly cycle (Tuesday sunset, per Shmuel's
// 365.25-day year). Ported from @hebcal/core holidays.js getBirkatHaChama:
// scan a 41-day window starting 1 Nisan (20 Adar II in leap years) for the
// absolute day satisfying a modular condition. In hebcal's Rata-Die
// absolute-day scale the test is (abs + 1373429) % 10227 == 172; our absolute
// day differs from Rata Die by exactly 1373429, so in our scale it reduces
// to abs % 10227 == 171. This reproduces the traditional dates exactly,
// including rare Adar II occurrences (27 Adar II 5461, 29 Adar II 5993)
// and future drift into Iyyar.
const (
	hachamaCycleDays      = 10227 // 28 years of 365.25 days
	hachamaCycleRemainder = 171
)

// HachamaForYear returns the Hebrew date of Birkat HaChama in year y,
// or ok=false if year y is not a cycle year.
func HachamaForYear(y int) (hebrew.Date, bool) {
	startMonth, startDay := 1, 1 // 1 Nisan
	if hebrew.IsLeap(y) {
		startMonth, startDay = 13, 20 // 20 Adar II
	}
	base, ok := hebrew.ToAbsolute(hebrew.Date{Year: y, Month: startMonth, Day: startDay})
	if !ok {
		return hebrew.Date{}, false
	}
	for day := 0; day <= 40; day++ {
		abs := base + day
		if abs%hachamaCycleDays == hachamaCycleRemainder {
			return hebrew.FromAbsolute(abs), true
		}
	}
	return hebrew.Date{}, false
}

// IsHachamaYear reports whether year y contains Birkat HaChama.
func IsHachamaYear(y int) bool {
	_, ok := HachamaForYear(y)
	return ok
}

// NextHachama returns the next Birkat HaChama Hebrew date strictly after
// the given Hebrew date, searching forward up to 200 years.
func NextHachama(from hebrew.Date) (hebrew.Date, bool) {
	fromAbs, ok := hebrew.ToAbsolute(from)
	if !ok {
		return hebrew.Date{}, false
	}
	for y := from.Year; y <= from.Year+200; y++ {
		if d, ok := HachamaForYear(y); ok {
			if a, ok2 := hebrew.ToAbsolute(d); ok2 && a > fromAbs {
				return d, true
			}
		}
	}
	return hebrew.Date{}, false
}

// HachamaGregorian converts a Hachama Hebrew date to a civil time at noon
// UTC of that day (for display purposes).
func HachamaGregorian(h hebrew.Date) (time.Time, bool) {
	g, ok := hebrew.HebrewToGregorian(h)
	if !ok {
		return time.Time{}, false
	}
	return time.Date(g.Year, time.Month(g.Month), g.Day, 12, 0, 0, 0, time.UTC), true
}

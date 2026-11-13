package observance

import "github.com/lstep/jewish-zmanim/internal/hebrew"

// YahrzeitInYear returns the date a yahrzeit observed in Hebrew year y.
//
// Rules implemented (mainstream Ashkenazi/Sephardi-common practice):
//   - Same month and day in year y.
//   - A date in Adar (month 12) is observed in Adar II (month 13) of leap
//     years; a date in Adar II observed in a common year falls in Adar.
//   - If the day does not exist in year y (e.g. 30 Cheshvan or 30 Kislev in
//     a year when the month has 29 days), the observance is on the last day
//     of that month.
//   - Yahrzeit is never postponed for Shabbat or Yom Tov.
func YahrzeitInYear(h hebrew.Date, y int) hebrew.Date {
	m := h.Month
	switch {
	case m == 13 && !hebrew.IsLeap(y):
		m = 12 // Adar II -> Adar in common years
	case m == 12 && hebrew.IsLeap(y):
		m = 13 // Adar -> Adar II in leap years
	}
	day := h.Day
	for day > 0 {
		cand := hebrew.Date{Year: y, Month: m, Day: day}
		if _, ok := hebrew.ToAbsolute(cand); ok {
			return cand
		}
		day--
	}
	// Unreachable for valid months; fall back to day 1.
	return hebrew.Date{Year: y, Month: m, Day: 1}
}

// Package hebrew implements the arithmetic Hebrew calendar: leap years,
// molad (mean lunar conjunction) calculations, Rosh Hashanah postponements
// (dechiyot), month lengths, and conversions between Hebrew dates and an
// absolute day count / Julian Day Number / Gregorian / Julian calendars.
//
// All formulas follow Reingold & Dershowitz, Calendrical Calculations,
// Hebrew calendar chapter; constants verified against hebcal-java.
//
// Month numbering: Nisan=1 .. Elul=6, Tishri=7 .. Adar=12, Adar II=13
// (leap years only). This matches hebcal and most Hebrew-calendar libraries.
package hebrew

// Date is a Hebrew calendar date.
type Date struct {
	Year  int // Anno Mundi
	Month int // 1=Nisan .. 6=Elul, 7=Tishri .. 12=Adar, 13=Adar II (leap)
	Day   int
}

// String returns "d MonthName y" e.g. "15 Nisan 5784".
func (d Date) String() string {
	return itoa(d.Day) + " " + MonthName(d.Month) + " " + itoa(d.Year)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// Month names in Nisan-first numbering.
var monthNames = []string{
	"", "Nisan", "Iyar", "Sivan", "Tammuz", "Av", "Elul",
	"Tishri", "Cheshvan", "Kislev", "Tevet", "Shvat",
	"Adar", "Adar II",
}

// MonthName returns the English name of a Hebrew month (1-13).
func MonthName(m int) string {
	if m < 1 || m > 13 {
		return "?"
	}
	return monthNames[m]
}

// IsLeap reports whether year y is a Hebrew leap year
// (has Adar I and Adar II). Leap iff (7y+1) mod 19 < 7.
func IsLeap(y int) bool {
	return (7*y+1)%19 < 7
}

// monthsElapsed returns the number of whole months elapsed before year y
// (i.e., months in years 1..y-1).
func monthsElapsed(y int) int {
	r := (y - 1) % 19
	return 235*((y-1)/19) + 12*r + (7*r+1)/19
}

// monthIndex maps (year, Nisan-numbered month) to the 0-based index within
// the year counting from Tishri. For common years months map:
// 7(Tishri)->0 ... 12(Adar)->5, 1(Nissan)->6 ... 6(Elul)->11.
// For leap years Adar II (13) -> 6 and Nissan (1) -> 7 ... Elul (6) -> 12.
func monthIndex(y, m int) int {
	if IsLeap(y) {
		switch {
		case m >= 7 && m <= 12:
			return m - 7 // Tishri..Adar I
		case m == 13:
			return 6 // Adar II
		default: // 1..6
			return m + 6 // Nissan..Elul
		}
	}
	switch {
	case m >= 7: // Tishri..Adar (m=12 -> 5)
		return m - 7
	default: // Nissan..Elul -> 6..11
		return m + 5
	}
}

// monthOfIndex is the inverse of monthIndex.
func monthOfIndex(y, idx int) int {
	if IsLeap(y) {
		switch {
		case idx <= 5:
			return idx + 7 // Tishri..Adar I
		case idx == 6:
			return 13 // Adar II
		default:
			return idx - 6 // Nissan..Elul
		}
	}
	switch {
	case idx <= 5:
		return idx + 7
	default:
		return idx - 5
	}
}

// yearMonths returns the number of months in year y (12 or 13).
func yearMonths(y int) int {
	if IsLeap(y) {
		return 13
	}
	return 12
}

// moladParts returns the molad (conjunction) of Rosh Hashanah of year y as
// (absoluteDay, chalakimWithinDay). absoluteDay 1 = Monday 1 Tishri year 1.
// Implements the canonical formula from Calendrical Calculations.
func roshHashanahDay(y int) int {
	// monthsElapsed in years < y:
	m := monthsElapsed(y)
	partsElapsed := 204 + 793*(m%1080)
	hoursElapsed := 5 + 12*m + 793*(m/1080) + partsElapsed/1080
	conjDay := 1 + 29*m + hoursElapsed/24
	conjParts := 1080*(hoursElapsed%24) + partsElapsed%1080

	// Dechiyot (postponements), evaluated in order.
	if conjParts >= 19440 { // molad zaken: molad at/after 18h
		conjDay++
		conjParts = 0
	}
	if conjDay%7 == 2 && conjParts >= 9924 && !IsLeap(y) { // GaTRaD
		conjDay++
		conjParts = 0
	}
	if conjDay%7 == 1 && conjParts >= 16789 && IsLeap(y-1) { // BeTuTaKaPaT
		conjDay++
		conjParts = 0
	}
	// Lo ADU Rosh: not Sunday(0), Wednesday(3), Friday(5)
	if r := conjDay % 7; r == 0 || r == 3 || r == 5 {
		conjDay++
	}
	return conjDay
}

// RoshHashanah returns the absolute day number of 1 Tishri of year y.
func RoshHashanah(y int) int { return roshHashanahDay(y) }

// daysInYear returns the number of days in year y
// (353/354/355 common, 383/384/385 leap).
func daysInYear(y int) int {
	return roshHashanahDay(y+1) - roshHashanahDay(y)
}

// DaysInYear returns the number of days in year y.
func DaysInYear(y int) int { return daysInYear(y) }

// monthLengths returns the lengths (days) of each month of year y,
// indexed by 0-based monthIndex (Tishri=0).
func monthLengths(y int) [14]int {
	var l [14]int
	if IsLeap(y) {
		copy(l[:], []int{30, 29, 30, 29, 30, 30, 29, 30, 29, 30, 29, 30, 29})
		// idx:0 Tishri30,1 Cheshvan29,2 Kislev30,3 Tevet29,4 Shvat30,
		// 5 AdarI30,6 AdarII29,7 Nissan30,8 Iyar29,9 Sivan30,10 Tammuz29,
		// 11 Av30,12 Elul29
	} else {
		copy(l[:], []int{30, 29, 30, 29, 30, 29, 30, 29, 30, 29, 30, 29})
		// idx:0 Tishri30,1 Cheshvan29,2 Kislev30,3 Tevet29,4 Shvat30,
		// 5 Adar29,6 Nissan30,7 Iyar29,8 Sivan30,9 Tammuz29,10 Av30,11 Elul29
	}
	// Adjust Cheshvan/Kislev by year type. Common base 354, leap base 384;
	// deficient=-1 -> (29,29), regular=0 -> (29,30), complete=+1 -> (30,30).
	d := daysInYear(y)
	base := d - 354
	if IsLeap(y) {
		base = d - 384
	}
	switch {
	case base < 0: // deficient: Cheshvan29 Kislev29
		l[1], l[2] = 29, 29
	case base > 0: // complete: Cheshvan30 Kislev30
		l[1], l[2] = 30, 30
	default: // regular: Cheshvan29 Kislev30
		l[1], l[2] = 29, 30
	}
	return l
}

// CheshvanKislev returns the lengths (days) of Cheshvan and Kislev
// for year y, accounting for the year type (deficient/regular/complete).
func CheshvanKislev(y int) (cheshvan, kislev int) {
	l := monthLengths(y)
	return l[1], l[2]
}

// daysBeforeMonth returns days from 1 Tishri of year y to the 1st of
// month m (Nisan-numbered), i.e. sum of lengths of preceding months.
func daysBeforeMonth(y, m int) int {
	idx := monthIndex(y, m)
	l := monthLengths(y)
	sum := 0
	for i := 0; i < idx; i++ {
		sum += l[i]
	}
	return sum
}

// ToAbsolute converts a Hebrew date to absolute day count
// (day 1 = Monday 1 Tishri year 1). Validates the date.
func ToAbsolute(d Date) (int, bool) {
	if d.Year < 1 || d.Month < 1 || d.Month > 13 {
		return 0, false
	}
	if IsLeap(d.Year) {
		if d.Month == 13 || (d.Month >= 1 && d.Month <= 12) {
			// ok
		} else {
			return 0, false
		}
	} else if d.Month == 13 {
		return 0, false
	}
	idx := monthIndex(d.Year, d.Month)
	l := monthLengths(d.Year)
	if idx < 0 || idx >= yearMonths(d.Year) || d.Day < 1 || d.Day > l[idx] {
		return 0, false
	}
	return roshHashanahDay(d.Year) + daysBeforeMonth(d.Year, d.Month) + d.Day - 1, true
}

// FromAbsolute converts an absolute day count to a Hebrew date.
// Approximate then adjust; O(1) via closed-form year estimate.
func FromAbsolute(abs int) Date {
	if abs < 1 {
		return Date{}
	}
	// Estimate year: avg year ~365.2425 days, RH year 1 at abs 1.
	y := 1 + int(float64(abs-1)/365.2425)
	for roshHashanahDay(y+1) <= abs {
		y++
	}
	for roshHashanahDay(y) > abs {
		y--
	}
	rel := abs - roshHashanahDay(y)
	l := monthLengths(y)
	idx := 0
	for rel >= l[idx] {
		rel -= l[idx]
		idx++
	}
	return Date{Year: y, Month: monthOfIndex(y, idx), Day: rel + 1}
}

// Weekday returns the day of week for an absolute day.
// absDay 1 = Monday. 0=Sunday,1=Monday,...,6=Saturday.
func Weekday(abs int) int {
	// JDN(abs) = abs + 347997; JDN mod 7: 0=Mon,1=Tue,...,6=Sun.
	j := (abs + 347997) % 7
	if j < 0 {
		j += 7
	}
	// j: 0=Mon,1=Tue,...,6=Sun -> convert to Sun=0..Sat=6
	return (j + 1) % 7
}

// IsShabbat reports whether absolute day abs is a Saturday.
func IsShabbat(abs int) bool { return Weekday(abs) == 6 }

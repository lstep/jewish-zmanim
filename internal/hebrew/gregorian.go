package hebrew

// JDN conversion: absolute day <-> Julian Day Number <-> Gregorian/Julian.
// JDN(absDay) = absDay + 347997 (absDay 1 = JDN 347998, Monday
// September 8, 3761 BCE proleptic Julian; the Beharad molad of
// Monday 5h204p falls within this Hebrew day).

// JDN returns the Julian Day Number (civil-day convention) of an absolute
// Hebrew day count.
func JDN(abs int) int { return abs + 347997 }

// AbsoluteFromJDN is the inverse of JDN.
func AbsoluteFromJDN(j int) int { return j - 347997 }

// jdnToGregorian converts JDN (integer, noon-based convention) to
// year/month/day in the proleptic Gregorian calendar.
// Richards' algorithm (Calendrical Calculations).
func jdnToGregorian(j int) (y, m, d int) {
	a := j + 32044
	b := (4*a + 3) / 146097
	c := a - (146097*b)/4
	d2 := (4*c + 3) / 1461
	e := c - (1461*d2)/4
	m2 := (5*e + 2) / 153
	d = e - (153*m2+2)/5 + 1
	m = m2 + 3 - 12*(m2/10)
	y = 100*b + d2 - 4800 + m2/10
	return
}

// jdnToJulian converts JDN to proleptic Julian calendar date.
func jdnToJulian(j int) (y, m, d int) {
	c := j + 1401
	d2 := (4*c + 3) / 1461
	e := c - (1461*d2)/4
	m2 := (5*e + 2) / 153
	d = e - (153*m2+2)/5 + 1
	m = m2 + 3 - 12*(m2/10)
	y = d2 - 4716 + m2/10
	return
}

// GregorianToJDN converts a proleptic Gregorian date to JDN.
func GregorianToJDN(y, m, d int) int {
	if m <= 2 {
		y--
		m += 12
	}
	a := y / 100
	b := 2 - a + a/4
	return (int)(365.25*float64(y+4716)) + int(30.6001*float64(m+1)) + d + b - 1524
}

// JulianToJDN converts a proleptic Julian date to JDN.
func JulianToJDN(y, m, d int) int {
	if m <= 2 {
		y--
		m += 12
	}
	return (int)(365.25*float64(y+4716)) + int(30.6001*float64(m+1)) + d + 1524 - 2
}

// GregorianDate is a Gregorian calendar date.
type GregorianDate struct {
	Year  int
	Month int
	Day   int
}

// HebrewToGregorian converts a Hebrew date to proleptic Gregorian.
func HebrewToGregorian(h Date) (GregorianDate, bool) {
	abs, ok := ToAbsolute(h)
	if !ok {
		return GregorianDate{}, false
	}
	y, m, d := jdnToGregorian(JDN(abs))
	return GregorianDate{y, m, d}, true
}

// HebrewToJulian converts a Hebrew date to proleptic Julian.
func HebrewToJulian(h Date) (GregorianDate, bool) {
	abs, ok := ToAbsolute(h)
	if !ok {
		return GregorianDate{}, false
	}
	y, m, d := jdnToJulian(JDN(abs))
	return GregorianDate{y, m, d}, true
}

// GregorianToHebrew converts a proleptic Gregorian date to Hebrew.
func GregorianToHebrew(g GregorianDate) Date {
	return FromAbsolute(AbsoluteFromJDN(GregorianToJDN(g.Year, g.Month, g.Day)))
}

// JulianToHebrew converts a proleptic Julian date to Hebrew.
func JulianToHebrew(g GregorianDate) Date {
	return FromAbsolute(AbsoluteFromJDN(JulianToJDN(g.Year, g.Month, g.Day)))
}

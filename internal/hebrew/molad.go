package hebrew

// Molad returns the mean lunar conjunction (molad) of Hebrew month m
// (Nisan-numbered) of year y as (absoluteDay, chalakimWithinDay).
// chalakimWithinDay is the time since civil-day start in 1/1080-hour
// units: 5604 = 5h 204p = 05:11:20.
func Molad(y, m int) (absDay, chalakim int, ok bool) {
	if y < 1 || m < 1 || m > 13 || (!IsLeap(y) && m == 13) {
		return 0, 0, false
	}
	me := monthsElapsed(y) + monthIndex(y, m)
	// epoch: molad of Tishri year 1 = day 1, 5h204p => 31524 chalakim
	// since absolute epoch origin; day boundaries every 25920 chalakim.
	total := 31524 + me*765433
	absDay = total / 25920
	tod := total % 25920
	if absDay < 1 {
		return 0, 0, false
	}
	return absDay, tod, true
}

// MoladTime returns hour/minute/second-of-day for a molad's time-of-day.
func MoladTime(chalakim int) (hour, min, sec int) {
	// 1080 chalakim = 1 hour = 3600s => 1 chalak = 10/3 s.
	secs := chalakim * 10 / 3
	return secs / 3600, (secs / 60) % 60, secs % 60
}

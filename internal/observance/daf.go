package observance

import (
	"sort"
	"time"

	"github.com/lstep/jewish-zmanim/internal/hebrew"
)

// Daf Yomi tractate table. Each entry contributes (Blat-1) pages to the
// 2,711-day cycle (dafim are numbered from 2). Ported from hebcal's
// dafyomi.c shas[] table — the authoritative schedule.
type dafTractate struct {
	Name   string
	Hebrew string
	Blat   int // last daf number
}

var dafTractates = []dafTractate{
	{"Berachot", "ברכות", 64}, {"Shabbat", "שבת", 157}, {"Eruvin", "עירובין", 105},
	{"Pesachim", "פסחים", 121}, {"Shekalim", "שקלים", 22}, {"Yoma", "יומא", 88},
	{"Sukkah", "סוכה", 56}, {"Beitzah", "ביצה", 40}, {"Rosh Hashanah", "ראש השנה", 35},
	{"Ta'anit", "תענית", 31}, {"Megillah", "מגילה", 32}, {"Moed Katan", "מועד קטן", 29},
	{"Chagigah", "חגיגה", 27}, {"Yevamot", "יבמות", 122}, {"Ketubot", "כתובות", 112},
	{"Nedarim", "נדרים", 91}, {"Nazir", "נזיר", 66}, {"Sotah", "סוטה", 49},
	{"Gittin", "גיטין", 90}, {"Kiddushin", "קידושין", 82}, {"Bava Kamma", "בבא קמא", 119},
	{"Bava Metzia", "בבא מציעא", 119}, {"Bava Batra", "בבא בתרא", 176}, {"Sanhedrin", "סנהדרין", 113},
	{"Makkot", "מכות", 24}, {"Shevuot", "שבועות", 49}, {"Avodah Zarah", "עבודה זרה", 76},
	{"Horayot", "הוריות", 14}, {"Zevachim", "זבחים", 120}, {"Menachot", "מנחות", 110},
	{"Chullin", "חולין", 142}, {"Bekhorot", "בכורות", 61}, {"Arakhin", "ערכין", 34},
	{"Temurah", "תמורה", 34}, {"Keritot", "כריתות", 28},
	// Meilah volume: Meilah + Kinnim + Tamid + Middot.
	{"Meilah", "מעילה", 22}, {"Kinnim", "קנים", 4}, {"Tamid", "תמיד", 9}, {"Middot", "מדות", 5},
	{"Niddah", "נדה", 73},
}

// dafCycleLen is the total length of one Daf Yomi cycle in days.
const dafCycleLen = 2711

// dafEpochAbs is the absolute day of Berachot 2 (daf index 0) of cycle 14,
// which began on Sunday, January 5, 2020 (Gregorian).
var dafEpochAbs = func() int {
	j := hebrew.GregorianToJDN(2020, 1, 5)
	return hebrew.AbsoluteFromJDN(j)
}()

// dafIndex maps an absolute day to its position in the cycle (0..2710).
func dafIndex(absDay int) int {
	d := absDay - dafEpochAbs
	d %= dafCycleLen
	if d < 0 {
		d += dafCycleLen
	}
	return d
}

// dafDafOffsets adjusts the displayed daf number for Kinnim, Tamid and
// Middot, whose printed foliation differs from the Sefaria page count
// (ported from hebcal-learning DAF_OFFSETS).
var dafDafOffsets = map[int]int{36: 21, 37: 24, 38: 32}

// cumulative page offsets: entry i covers cycle days [start[i], start[i]+len_i)
// where len_i = Blat-1.
var dafStarts []int

func init() {
	dafStarts = make([]int, len(dafTractates))
	sum := 0
	for i, t := range dafTractates {
		dafStarts[i] = sum
		sum += t.Blat - 1
	}
	if sum != dafCycleLen {
		panic("daf tractate table sums to " + itoa(sum) + ", want 2711")
	}
}

// DafYomi returns the Daf Yomi for a Gregorian date.
type DafYomi struct {
	Tractate string
	Hebrew   string
	Daf      int // daf number within tractate (starts at 2)
	Index    int // 0-based day in cycle
	Cycle    int // 1-based cycle number (cycle 14 = 2020-2027)
}

// DafYomiFor returns the Daf Yomi on a civil Gregorian date.
func DafYomiFor(t time.Time) DafYomi {
	g := hebrew.GregorianDate{Year: t.Year(), Month: int(t.Month()), Day: t.Day()}
	absDay := hebrew.AbsoluteFromJDN(hebrew.GregorianToJDN(g.Year, g.Month, g.Day))
	return dafForAbs(absDay)
}

func dafForAbs(absDay int) DafYomi {
	idx := dafIndex(absDay)
	// binary search for tractate
	i := sort.Search(len(dafStarts), func(i int) bool {
		return idx < dafStarts[i]+dafTractates[i].Blat-1
	})
	if i >= len(dafTractates) {
		i = len(dafTractates) - 1
	}
	t := dafTractates[i]
	daf := idx - dafStarts[i] + 2 + dafDafOffsets[i]
	// cycle number: days since epoch / 2711, cycle 14 began at epoch.
	cycle := 14
	if absDay < dafEpochAbs {
		cycle = 14 - (dafEpochAbs-absDay+dafCycleLen-1)/dafCycleLen
	} else {
		cycle = 14 + (absDay-dafEpochAbs)/dafCycleLen
	}
	return DafYomi{Tractate: t.Name, Hebrew: t.Hebrew, Daf: daf, Index: idx, Cycle: cycle}
}

// dafWeeklyEpochAbs is the absolute day Daf-a-Week cycle began:
// Sunday, March 6, 2005 (25 Adar I 5765).
var dafWeeklyEpochAbs = func() int {
	return hebrew.AbsoluteFromJDN(hebrew.GregorianToJDN(2005, 3, 6))
}()

// dafWeeklyCycleDays is one full Daf-a-Week cycle: each of the 2,711 daf
// slots is studied for a whole week (~52 years per cycle).
const dafWeeklyCycleDays = dafCycleLen * 7

// DafWeekly returns the Daf-a-Week tractate/daf for a Gregorian date.
// The same daf is studied all week; the result is constant within a week.
type DafWeekly struct {
	Tractate string
	Hebrew   string
	Daf      int
	Week     int // 0-based week in cycle
}

// DafWeeklyFor returns the Daf-a-Week reading on a civil Gregorian date.
func DafWeeklyFor(t time.Time) DafWeekly {
	absDay := hebrew.AbsoluteFromJDN(hebrew.GregorianToJDN(t.Year(), int(t.Month()), t.Day()))
	d := (absDay - dafWeeklyEpochAbs) % dafWeeklyCycleDays
	if d < 0 {
		d += dafWeeklyCycleDays
	}
	weekNum := d / 7
	// Walk tractates accumulating (Blat-1) weeks each, like dafForAbs.
	weeksSoFar := 0
	for i, tr := range dafTractates {
		weeksSoFar += tr.Blat - 1
		if weekNum < weeksSoFar {
			daf := tr.Blat + 1 - (weeksSoFar - weekNum) + dafDafOffsets[i]
			return DafWeekly{Tractate: tr.Name, Hebrew: tr.Hebrew, Daf: daf, Week: weekNum}
		}
	}
	// unreachable: table sums to the cycle length
	last := dafTractates[len(dafTractates)-1]
	return DafWeekly{Tractate: last.Name, Hebrew: last.Hebrew, Daf: last.Blat, Week: weekNum}
}

// OmerCount returns the Omer count (1..49) for a Hebrew date, or 0 if not
// in the Omer period (16 Nisan - 5 Sivan).
func OmerCount(h hebrew.Date) int {
	start := hebrew.Date{Year: h.Year, Month: 1, Day: 16}
	end := hebrew.Date{Year: h.Year, Month: 3, Day: 5}
	a0, ok0 := hebrew.ToAbsolute(start)
	a1, ok1 := hebrew.ToAbsolute(end)
	a, ok := hebrew.ToAbsolute(h)
	if !ok0 || !ok1 || !ok || a < a0 || a > a1 {
		return 0
	}
	return a - a0 + 1
}

// IsShmita reports whether Hebrew year y is a Shmita (7th) year.
func IsShmita(y int) bool { return y%7 == 0 }

// IsYovelCandidate reports nominal Yovel (50th) years (y%50==0).
func IsYovelCandidate(y int) bool { return y%50 == 0 }

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [12]byte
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

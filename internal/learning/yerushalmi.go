package learning

// Yerushalmi Yomi (Jerusalem Talmud Daf Yomi), ported from
// hebcal/hebcal-learning yerushalmiBase.ts (BSD-2-Clause). Two editions
// with different page numberings, cycle lengths and skip rules.

import (
	"time"

	"github.com/lstep/jewish-zmanim/internal/hebrew"
)

type yomiShasEntry struct {
	name string
	dap  int
}

type yomiConfig struct {
	ed       string
	startAbs int
	skipFast bool // skip Yom Kippur and observed Tisha B'Av
	shas     []yomiShasEntry
	numDapim int
}

func newYomiConfig(ed string, startAbs int, skipFast bool, table []yomiShasEntry) *yomiConfig {
	c := &yomiConfig{ed: ed, startAbs: startAbs, skipFast: skipFast, shas: table}
	for _, e := range table {
		c.numDapim += e.dap
	}
	return c
}

var (
	yerushalmiVilnaEpoch         = absOfYMD(1980, 2, 2)   // Vilna edition start
	yerushalmiSchottensteinEpoch = absOfYMD(2022, 11, 14) // Schottenstein edition start

	yerushalmiVilnaShas = []yomiShasEntry{
		{"Berakhot", 68}, {"Peah", 37}, {"Demai", 34}, {"Kilayim", 44},
		{"Sheviit", 31}, {"Terumot", 59}, {"Maasrot", 26}, {"Maaser Sheni", 33},
		{"Challah", 28}, {"Orlah", 20}, {"Bikkurim", 13}, {"Shabbat", 92},
		{"Eruvin", 65}, {"Pesachim", 71}, {"Beitzah", 22}, {"Rosh Hashanah", 22},
		{"Yoma", 42}, {"Sukkah", 26}, {"Taanit", 26}, {"Shekalim", 33},
		{"Megillah", 34}, {"Chagigah", 22}, {"Moed Katan", 19}, {"Yevamot", 85},
		{"Ketubot", 72}, {"Sotah", 47}, {"Nedarim", 40}, {"Nazir", 47},
		{"Gittin", 54}, {"Kiddushin", 48}, {"Bava Kamma", 44}, {"Bava Metzia", 37},
		{"Bava Batra", 34}, {"Shevuot", 44}, {"Makkot", 9}, {"Sanhedrin", 57},
		{"Avodah Zarah", 37}, {"Horayot", 19}, {"Niddah", 13},
	}

	yerushalmiSchottensteinShas = []yomiShasEntry{
		{"Berakhot", 94}, {"Peah", 73}, {"Demai", 77}, {"Kilayim", 84},
		{"Sheviit", 87}, {"Terumot", 107}, {"Maasrot", 46}, {"Maaser Sheni", 59},
		{"Challah", 49}, {"Orlah", 42}, {"Bikkurim", 26}, {"Shabbat", 113},
		{"Eruvin", 71}, {"Pesachim", 86}, {"Shekalim", 61}, {"Yoma", 57},
		{"Sukkah", 33}, {"Beitzah", 49}, {"Rosh Hashanah", 27}, {"Taanit", 31},
		{"Megillah", 41}, {"Chagigah", 28}, {"Moed Katan", 23}, {"Yevamot", 88},
		{"Ketubot", 77}, {"Nedarim", 42}, {"Nazir", 53}, {"Sotah", 52},
		{"Gittin", 53}, {"Kiddushin", 53}, {"Bava Kamma", 40}, {"Bava Metzia", 35},
		{"Bava Batra", 39}, {"Sanhedrin", 75}, {"Shevuot", 49}, {"Avodah Zarah", 34},
		{"Makkot", 11}, {"Horayot", 18}, {"Niddah", 11},
	}

	yerushalmiVilna         = newYomiConfig("vilna", yerushalmiVilnaEpoch, true, yerushalmiVilnaShas)
	yerushalmiSchottenstein = newYomiConfig("schottenstein", yerushalmiSchottensteinEpoch, false, yerushalmiSchottensteinShas)
)

// YerushalmiReading is one day's Yerushalmi Yomi page.
type YerushalmiReading struct {
	Tractate string
	Blatt    int
	Edition  string // "vilna" or "schottenstein"
}

// yomKippurAbs returns the absolute day of Yom Kippur (10 Tishrei) of
// Hebrew year y.
func yomKippurAbs(y int) int {
	a, _ := hebrew.ToAbsolute(hebrew.Date{Year: y, Month: 7, Day: 10})
	return a
}

// tishaBavObservedAbs returns the absolute day of the observed Tisha
// B'Av: 9 Av, deferred to 10 Av when the 9th is Shabbat.
func tishaBavObservedAbs(y int) int {
	a, _ := hebrew.ToAbsolute(hebrew.Date{Year: y, Month: 5, Day: 9})
	if hebrew.Weekday(a) == 6 { // Shabbat
		a++
	}
	return a
}

// yomiSkipDay reports whether the Hebrew date is a skipped fast day for
// the Vilna edition: Yom Kippur, or Tisha B'Av (9 Av unless Shabbat, in
// which case the observed 10 Av).
func yomiSkipDay(h hebrew.Date) bool {
	a, ok := hebrew.ToAbsolute(h)
	if !ok {
		return false
	}
	if h.Month == 7 && h.Day == 10 { // Yom Kippur
		return true
	}
	if h.Month == 5 {
		if h.Day == 9 && hebrew.Weekday(a) != 6 {
			return true
		}
		if h.Day == 10 && hebrew.Weekday(a) == 0 { // Sunday
			return true
		}
	}
	return false
}

// skippedDaysBefore counts skipped fast days strictly before abs,
// assuming every year has exactly one Yom Kippur and one Tisha B'Av.
func skippedDaysBefore(abs int) int {
	year := hebrew.FromAbsolute(abs).Year
	n := 2 * year
	if yomKippurAbs(year) < abs {
		n++
	}
	if tishaBavObservedAbs(year) < abs {
		n++
	}
	return n
}

// yomiReadingsBefore returns the number of reading days in
// [startAbs, cday).
func yomiReadingsBefore(c *yomiConfig, cday int) int {
	elapsed := cday - c.startAbs
	if !c.skipFast {
		return elapsed
	}
	return elapsed - (skippedDaysBefore(cday) - skippedDaysBefore(c.startAbs))
}

// yerushalmiYomiFor computes the reading for absolute day cday.
func yerushalmiYomiFor(c *yomiConfig, cday int) (YerushalmiReading, bool) {
	h := hebrew.FromAbsolute(cday)
	if c.skipFast && yomiSkipDay(h) {
		return YerushalmiReading{}, false
	}
	total := yomiReadingsBefore(c, cday) % c.numDapim
	for _, s := range c.shas {
		if total < s.dap {
			return YerushalmiReading{Tractate: s.name, Blatt: total + 1, Edition: c.ed}, true
		}
		total -= s.dap
	}
	return YerushalmiReading{}, false
}

// YerushalmiVilnaFor returns the Vilna-edition reading (~4.25-year
// cycle, skips Yom Kippur and Tisha B'Av).
func YerushalmiVilnaFor(t time.Time) (YerushalmiReading, bool) {
	abs := absOf(t)
	if abs < yerushalmiVilnaEpoch {
		return YerushalmiReading{}, false
	}
	return yerushalmiYomiFor(yerushalmiVilna, abs)
}

// YerushalmiSchottensteinFor returns the Schottenstein-edition reading
// (~6-year cycle, does not skip fast days).
func YerushalmiSchottensteinFor(t time.Time) (YerushalmiReading, bool) {
	abs := absOf(t)
	if abs < yerushalmiSchottensteinEpoch {
		return YerushalmiReading{}, false
	}
	return yerushalmiYomiFor(yerushalmiSchottenstein, abs)
}

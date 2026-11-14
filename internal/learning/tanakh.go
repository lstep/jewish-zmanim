package learning

// Tanakh Yomi (Masoretic sedarim), ported from
// hebcal/hebcal-learning tanakhYomiBase.ts (BSD-2-Clause).
// Annual cycle beginning 23 Tishrei (day after Shmini Atzeret in
// Israel); began 26 Oct 1948 (23 Tishrei 5709). Skips Shabbat and
// the major festivals on the Israel schedule. Leap years have ~25
// extra reading days absorbed by a second Chronicles block.

import (
	_ "embed"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/lstep/jewish-zmanim/internal/hebrew"
)

//go:embed data/masoretic.json
var masoreticJSON []byte

var masoretic struct {
	Split   map[string]map[string]string `json:"split"`
	Regular map[string][]string          `json:"regular"`
}

type tanakhBook struct {
	name  string
	blatt int
}

var tanakhSederBooks = []tanakhBook{
	{"Joshua", 14}, {"Judges", 14}, {"Samuel", 34}, {"Kings", 35},
	{"Isaiah", 26}, {"Jeremiah", 31}, {"Ezekiel", 29},
	{"Minor Prophets", 21}, {"Psalms", 19}, {"Proverbs", 8},
	{"Job", 8}, {"Song of Songs", 1}, {"Ruth", 1}, {"Lamentations", 1},
	{"Ecclesiastes", 4}, {"Esther", 5}, {"Daniel", 7},
	{"Ezra and Nehemiah", 10}, {"Chronicles", 25}, {"Chronicles", 25},
}

var tanakhEpoch = absOfYMD(1948, 10, 26)

func init() {
	if err := json.Unmarshal(masoreticJSON, &masoretic); err != nil {
		panic("masoretic.json: " + err.Error())
	}
}

// TanakhYomi is one day's reading.
type TanakhYomi struct {
	Book   string
	Seder  string // e.g. "23", "4.1", "1.5"
	Verses string
}

// tanakhSkipAbs reports whether absolute day abs is a non-reading day.
func tanakhSkipAbs(abs int) bool {
	h := hebrew.FromAbsolute(abs)
	if hebrew.Weekday(abs) == 6 {
		return true // Shabbat
	}
	dow := abs % 7 // 0=Sunday
	switch h.Month {
	case 7: // Tishri: RH, YK, Sukkot 1, Shmini Atzeret (Israel)
		return h.Day == 1 || h.Day == 2 || h.Day == 10 || h.Day == 15 || h.Day == 22
	case 1: // Nisan: Pesach 1 and 7 (Israel)
		return h.Day == 15 || h.Day == 21
	case 2: // Iyyar: Yom HaAtzma'ut
		return h.Day == yomHaAtzmautDay(h.Year)
	case 3: // Sivan: Shavuot (Israel)
		return h.Day == 6
	case 5: // Av: Tish'a B'Av, or 10 Av when 9 Av is Shabbat
		return h.Day == 9 || (h.Day == 10 && dow == 0)
	case 12: // Adar (common years): Purim
		return h.Day == 14 && !hebrew.IsLeap(h.Year)
	case 13: // Adar II (leap years): Purim
		return h.Day == 14
	}
	return false
}

// yomHaAtzmautDay mirrors dateYomHaZikaron in @hebcal/core.
func yomHaAtzmautDay(year int) int {
	pdow := absOfH(hebrew.Date{Year: year, Month: 1, Day: 15}) % 7
	if pdow == 0 {
		return 3
	} else if pdow == 6 {
		return 4
	} else if year >= 5764 && pdow == 2 {
		return 6
	}
	return 5
}

// countReadingDays counts non-skip days in [start, end).
func countReadingDays(start, end int) int {
	n := 0
	for abs := start; abs < end; abs++ {
		if !tanakhSkipAbs(abs) {
			n++
		}
	}
	return n
}

// tanakhTable is the per-year reading schedule after long-book
// adjustments.
type tanakhTable struct {
	books            []tanakhBook
	longRuth         bool
	longShirHaShirim bool
	longJeremiah     bool
	longJoshua       bool
}

func makeTanakhTable(year int) (tanakhTable, bool) {
	rh := absOfH(hebrew.Date{Year: year, Month: 7, Day: 1})
	rhNext := absOfH(hebrew.Date{Year: year + 1, Month: 7, Day: 1})
	numDays := countReadingDays(rh+22, rhNext+21+1)
	count := numDays
	if hebrew.IsLeap(year) {
		count -= 25
	}
	extra := count - 293
	t := tanakhTable{books: append([]tanakhBook(nil), tanakhSederBooks...)}
	switch extra {
	case 0:
	case 4:
		t.books[0] = tanakhBook{"Joshua", 15}
		t.longJoshua = true
		fallthrough
	case 3:
		t.books[5] = tanakhBook{"Jeremiah", 32}
		t.longJeremiah = true
		fallthrough
	case 2:
		t.books[11] = tanakhBook{"Song of Songs", 2}
		t.longShirHaShirim = true
		fallthrough
	case 1:
		t.books[12] = tanakhBook{"Ruth", 2}
		t.longRuth = true
	default:
		return t, false
	}
	return t, true
}

// tanakhSeder maps a 1-based day within a book to its seder label.
func (t tanakhTable) seder(name string, day int) string {
	if (t.longShirHaShirim && name == "Song of Songs") || (t.longRuth && name == "Ruth") {
		return "1." + strconv.Itoa(day)
	}
	if t.longJoshua && name == "Joshua" {
		return splitSeder(day, 4)
	}
	if t.longJeremiah && name == "Jeremiah" {
		return splitSeder(day, 9)
	}
	return strconv.Itoa(day)
}

func splitSeder(day, splitAt int) string {
	switch {
	case day < splitAt:
		return strconv.Itoa(day)
	case day == splitAt:
		return strconv.Itoa(splitAt) + ".1"
	case day == splitAt+1:
		return strconv.Itoa(splitAt) + ".2"
	}
	return strconv.Itoa(day - 1)
}

// masoreticVerses resolves a seder label to its verse range.
func masoreticVerses(name, seder string) string {
	if !strings.Contains(seder, ".") {
		n, err := strconv.Atoi(seder)
		if err != nil || n < 1 || n > len(masoretic.Regular[name]) {
			return ""
		}
		return masoretic.Regular[name][n-1]
	}
	if m, ok := masoretic.Split[name]; ok {
		return m[seder]
	}
	return ""
}

// absOfH converts a Hebrew date to absolute days.
func absOfH(h hebrew.Date) int {
	abs, _ := hebrew.ToAbsolute(h)
	return abs
}

// TanakhYomiFor returns the reading for a Gregorian date, or
// ok=false on skip days (Shabbat and festivals, Israel schedule)
// and before the cycle start.
func TanakhYomiFor(t time.Time) (TanakhYomi, bool) {
	h := hebrew.GregorianToHebrew(hebrew.GregorianDate{Year: t.Year(), Month: int(t.Month()), Day: t.Day()})
	abs, ok := hebrew.ToAbsolute(h)
	if !ok || abs < tanakhEpoch || tanakhSkipAbs(abs) {
		return TanakhYomi{}, false
	}
	rh := absOfH(hebrew.Date{Year: h.Year, Month: 7, Day: 1})
	startAbs := rh + 22 // 23 Tishrei
	if abs < startAbs {
		return tanakhEndOfPrevious(h, abs, rh)
	}
	total := countReadingDays(startAbs, abs)
	table, ok := makeTanakhTable(h.Year)
	if !ok {
		return TanakhYomi{}, false
	}
	for _, b := range table.books {
		if total < b.blatt {
			seder := table.seder(b.name, total+1)
			verses := masoreticVerses(b.name, seder)
			if verses == "" {
				return TanakhYomi{}, false
			}
			return TanakhYomi{Book: b.name, Seder: seder, Verses: verses}, true
		}
		total -= b.blatt
	}
	return TanakhYomi{}, false
}

// tanakhEndOfPrevious handles dates between Rosh Hashana and 23
// Tishrei, when the previous cycle is finishing Chronicles.
func tanakhEndOfPrevious(h hebrew.Date, abs, rh int) (TanakhYomi, bool) {
	rhDow := rh % 7 // 0=Sunday
	blatt := 12
	if rhDow == 4 {
		blatt = 11
	} else if rhDow == 6 {
		blatt = 10
	}
	blatt += countReadingDays(rh+2, abs)
	if blatt == 26 {
		return TanakhYomi{}, false
	}
	verses := masoreticVerses("Chronicles", strconv.Itoa(blatt))
	if verses == "" {
		return TanakhYomi{}, false
	}
	return TanakhYomi{Book: "Chronicles", Seder: strconv.Itoa(blatt), Verses: verses}, true
}

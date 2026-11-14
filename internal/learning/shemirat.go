package learning

// Sefer Shemirat HaLashon daily schedule, ported from
// hebcal/hebcal-learning shemiratHaLashonBase.ts (BSD-2-Clause).
// The schedule is Hebrew-calendar driven: each entry gives a
// (day, month) key for common years and one for leap years.
// Short Cheshvan/Kislev fold the missing 30th day's reading into
// the 29th. Cycle began 21 Shvat 5636 (~16 Feb 1876).

import (
	_ "embed"
	"strconv"
	"strings"

	"github.com/lstep/jewish-zmanim/internal/hebrew"
)

//go:embed data/shemirat.txt
var shemiratData string

type shemiratEntry struct {
	norm, leap [2]int // {day, month}
	book       int
	section    string
	b, e       string
}

var (
	shemiratSchedule []shemiratEntry
	shemiratEpochAbs int
)

func init() {
	shemiratEpochAbs, _ = hebrew.ToAbsolute(hebrew.Date{Year: 5636, Month: 11, Day: 21})
	for _, line := range strings.Split(strings.TrimSpace(shemiratData), "\n") {
		f := strings.Split(line, "|")
		if len(f) != 8 {
			panic("shemirat.txt: bad line " + line)
		}
		var e shemiratEntry
		var err error
		if e.norm[0], err = strconv.Atoi(f[0]); err != nil {
			panic(err)
		}
		if e.norm[1], err = strconv.Atoi(f[1]); err != nil {
			panic(err)
		}
		if e.leap[0], err = strconv.Atoi(f[2]); err != nil {
			panic(err)
		}
		if e.leap[1], err = strconv.Atoi(f[3]); err != nil {
			panic(err)
		}
		if e.book, err = strconv.Atoi(f[4]); err != nil {
			panic(err)
		}
		e.section, e.b, e.e = f[5], f[6], f[7]
		shemiratSchedule = append(shemiratSchedule, e)
	}
}

// ShemiratReading is one day's reading.
type ShemiratReading struct {
	Book    int // 1 or 2
	Section string
	Begin   string
	End     string
}

// shemiratLookup mirrors lookupReading: first match fixes book/section/
// begin, every match updates end (chained same-date entries extend it).
func shemiratLookup(day, month int, leap bool) (ShemiratReading, bool) {
	var r ShemiratReading
	found := false
	for _, e := range shemiratSchedule {
		d := e.norm
		if leap {
			d = e.leap
		}
		if d[0] == day && d[1] == month {
			if !found {
				r.Book, r.Section, r.Begin = e.book, e.section, e.b
				found = true
			}
			r.End = e.e
		}
	}
	return r, found
}

// ShemiratHaLashonFor returns the reading for a Hebrew date.
func ShemiratHaLashonFor(h hebrew.Date) (ShemiratReading, bool) {
	abs, ok := hebrew.ToAbsolute(h)
	if !ok || abs < shemiratEpochAbs {
		return ShemiratReading{}, false
	}
	leap := hebrew.IsLeap(h.Year)
	r, found := shemiratLookup(h.Day, h.Month, leap)
	if !found {
		return ShemiratReading{}, false
	}
	// On 29 Kislev of a short-Kislev year or 29 Cheshvan of a short-Cheshvan
	// year, fold the 30th's end into today's reading.
	if h.Day == 29 {
		ch, ki := hebrew.CheshvanKislev(h.Year)
		if (h.Month == 9 && ki == 29) || (h.Month == 8 && ch == 29) {
			if extra, ok := shemiratLookup(30, h.Month, leap); ok {
				r.End = extra.End
			}
		}
	}
	return r, true
}

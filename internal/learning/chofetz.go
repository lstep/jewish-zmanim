package learning

// Sefer Chofetz Chaim daily schedule, ported from
// hebcal/hebcal-learning chofetzChaimBase.ts (BSD-2-Clause).
// Hebrew-calendar driven with separate common-year ("simple") and
// leap-year tables; each entry carries a (day, month) key for each
// of the three years of the mini-cycle. Short Cheshvan/Kislev fold
// the missing 30th day's reading into the 29th.
// Cycle began 1 Tishri 5634 (~22 Sep 1873).

import (
	_ "embed"
	"strconv"
	"strings"

	"github.com/lstep/jewish-zmanim/internal/hebrew"
)

//go:embed data/chofetz.txt
var chofetzData string

type chofetzEntry struct {
	dates   [3][2]int // {day, month} for cycle years 1, 2, 3
	section string
	b, e    string
	eIsArr  bool
	eLast   string // last element when e is an array
}

var (
	chofetzSimple []chofetzEntry
	chofetzLeap   []chofetzEntry
	chofetzEpoch  int
)

func init() {
	chofetzEpoch, _ = hebrew.ToAbsolute(hebrew.Date{Year: 5634, Month: 7, Day: 1})
	for _, line := range strings.Split(strings.TrimSpace(chofetzData), "\n") {
		f := strings.Split(line, "|")
		if len(f) != 12 {
			panic("chofetz.txt: bad line " + line)
		}
		var e chofetzEntry
		for i := 0; i < 3; i++ {
			var err error
			if e.dates[i][0], err = strconv.Atoi(f[1+i*2]); err != nil {
				panic(err)
			}
			if e.dates[i][1], err = strconv.Atoi(f[2+i*2]); err != nil {
				panic(err)
			}
		}
		e.section, e.b, e.e = f[7], f[8], f[9]
		e.eIsArr = f[10] == "1"
		e.eLast = f[11]
		if f[0] == "leap" {
			chofetzLeap = append(chofetzLeap, e)
		} else {
			chofetzSimple = append(chofetzSimple, e)
		}
	}
}

// ChofetzReading is one day's reading.
type ChofetzReading struct {
	Section string
	Begin   string
	End     string
}

// chofetzLookup mirrors lookupReading: the first match fixes section and
// begin; every match updates end, with the source's array-end quirk
// (an array end collapses to its last element on the next match).
func chofetzLookup(readings []chofetzEntry, day, month int) (ChofetzReading, bool) {
	var r ChofetzReading
	found := false
	var pendLast string // non-empty while accumulated end is an array
	for _, e := range readings {
		for _, d := range e.dates {
			if d[0] == day && d[1] == month {
				if !found {
					r.Section, r.Begin = e.section, e.b
					found = true
				}
				if pendLast != "" {
					r.End = pendLast
					pendLast = ""
				} else {
					r.End = e.e
					if e.eIsArr {
						pendLast = e.eLast
					}
				}
			}
		}
	}
	return r, found
}

// ChofetzChaimFor returns the reading for a Hebrew date.
func ChofetzChaimFor(h hebrew.Date) (ChofetzReading, bool) {
	abs, ok := hebrew.ToAbsolute(h)
	if !ok || abs < chofetzEpoch {
		return ChofetzReading{}, false
	}
	readings := chofetzSimple
	if hebrew.IsLeap(h.Year) {
		readings = chofetzLeap
	}
	r, found := chofetzLookup(readings, h.Day, h.Month)
	if !found {
		return ChofetzReading{}, false
	}
	if h.Day == 29 {
		ch, ki := hebrew.CheshvanKislev(h.Year)
		if (h.Month == 9 && ki == 29) || (h.Month == 8 && ch == 29) {
			if extra, ok := chofetzLookup(readings, 30, h.Month); ok {
				r.End = extra.End
			}
		}
	}
	return r, true
}

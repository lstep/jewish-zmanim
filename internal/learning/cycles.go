package learning

// Daily-learning cycle registry: the single table that defines which
// cycles exist, their display names, and how each produces a Reading
// for a date. ForDateIL and CycleIDs both derive from it, so the set of
// cycles can never drift from what the CLI advertises. Cycle
// implementations live in the per-cycle files; this file only adapts
// them to the uniform cycleFunc signature.

import (
	"fmt"
	"strings"
	"time"

	"github.com/lstep/jewish-zmanim/internal/hebrew"
	"github.com/lstep/jewish-zmanim/internal/observance"
)

// Reading is one daily-learning result.
type Reading struct {
	Cycle   string `json:"cycle"`
	Name    string `json:"name"`
	Details string `json:"details"`
}

// Ctx carries the per-date inputs a cycle may need: the civil Gregorian
// date, its Hebrew date, and the Israel-schedule flag.
type Ctx struct {
	T  time.Time
	H  hebrew.Date
	IL bool
}

// cycleFunc returns the day's details string, or ok=false when the cycle
// has no reading today (epoch not reached, skip day, holiday).
type cycleFunc func(Ctx) (details string, ok bool)

type cycle struct {
	id   string
	name string
	fn   cycleFunc
}

// cycles is the registry, in output order. The two Talmud cycles are
// adapters over internal/observance, which owns the daf schedules.
var cycles = []cycle{
	{"mishna-yomi", "Mishna Yomi", func(c Ctx) (string, bool) { return MishnaYomi(c.T) }},
	{"perek-yomi", "Perek Yomi", func(c Ctx) (string, bool) { return PerekYomi(c.T) }},
	{"nach-yomi", "Nach Yomi", func(c Ctx) (string, bool) { return NachYomi(c.T) }},
	{"daily-psalms", "Daily Psalms", func(c Ctx) (string, bool) { return DailyPsalms(c.H), true }},
	{"rambam-1ch", "Daily Rambam (1 ch.)", func(c Ctx) (string, bool) { return DailyRambam1(c.T) }},
	{"rambam-3ch", "Daily Rambam (3 ch.)", func(c Ctx) (string, bool) { return DailyRambam3(c.T) }},
	{"sefer-hamitzvot", "Sefer HaMitzvot", func(c Ctx) (string, bool) { return SeferHaMitzvot(c.T) }},
	{"929", "929 Tanakh", func(c Ctx) (string, bool) {
		n, ok := Nine29For(c.T)
		if !ok {
			return "", false
		}
		return fmt.Sprintf("%s %d (cycle %d, ch. %d)", n.Book, n.BookChap, n.Cycle, n.Chapter), true
	}},
	{"kitzur", "Kitzur Shulchan Aruch", func(c Ctx) (string, bool) {
		return KitzurShulchanAruch(c.H, 'A')
	}},
	{"tanya", "Tanya Yomi", func(c Ctx) (string, bool) { return TanyaYomi(c.H) }},
	{"pirkei-avot", "Pirkei Avot", func(c Ctx) (string, bool) {
		chs, ok := PirkeiAvot(c.H, c.IL)
		if !ok {
			return "", false
		}
		parts := make([]string, len(chs))
		for i, ch := range chs {
			parts[i] = fmt.Sprint(ch)
		}
		return strings.Join(parts, "-"), true
	}},
	{"dirshu-amud", "Dirshu Amud Yomi", func(c Ctx) (string, bool) {
		a, ok := DirshuAmudFor(c.T)
		if !ok {
			return "", false
		}
		return fmt.Sprintf("%s %d%s", a.Tractate, a.Amud, a.Side), true
	}},
	{"yerushalmi-vilna", "Yerushalmi Yomi (Vilna)", func(c Ctx) (string, bool) {
		y, ok := YerushalmiVilnaFor(c.T)
		if !ok {
			return "", false
		}
		return fmt.Sprintf("%s %d", y.Tractate, y.Blatt), true
	}},
	{"yerushalmi-schottenstein", "Yerushalmi Yomi (Schottenstein)", func(c Ctx) (string, bool) {
		y, ok := YerushalmiSchottensteinFor(c.T)
		if !ok {
			return "", false
		}
		return fmt.Sprintf("%s %d", y.Tractate, y.Blatt), true
	}},
	{"shemirat-lashon", "Shemirat HaLashon", func(c Ctx) (string, bool) {
		s, ok := ShemiratHaLashonFor(c.H)
		if !ok {
			return "", false
		}
		book := fmt.Sprintf("Book %d", s.Book)
		if s.Book == 1 {
			book = "Book I"
		}
		details := book
		if s.Section != "x" {
			details += ", " + s.Section
		}
		return fmt.Sprintf("%s %s", details, rangeStr(s.Begin, s.End)), true
	}},
	{"chofetz-chaim", "Chofetz Chaim", func(c Ctx) (string, bool) {
		r, ok := ChofetzChaimFor(c.H)
		if !ok {
			return "", false
		}
		return fmt.Sprintf("%s %s", r.Section, rangeStr(r.Begin, r.End)), true
	}},
	{"arukh-shulchan", "Arukh HaShulchan Yomi", func(c Ctx) (string, bool) {
		return ArukhHaShulchanFor(c.T)
	}},
	{"dirshu-halacha", "Dirshu Daf HaYomi B'Halacha", func(c Ctx) (string, bool) {
		d, ok := DirshuHalachaFor(c.T)
		if !ok {
			return "", false
		}
		details := fmt.Sprintf("Shulchan Aruch OC %s", rangeStr(d.Begin, d.End))
		if d.Review {
			details += " (review)"
		} else if d.Daf > 0 {
			details += fmt.Sprintf(" (Mishnah Berurah %d%s)", d.Daf, d.Side)
		}
		return details, true
	}},
	{"tanakh-yomi", "Tanakh Yomi", func(c Ctx) (string, bool) {
		y, ok := TanakhYomiFor(c.T)
		if !ok {
			return "", false
		}
		verses := y.Verses
		if verses != "" && verses[0] >= '0' && verses[0] <= '9' {
			verses = y.Book + " " + verses
		}
		return fmt.Sprintf("%s Seder %s (%s)", y.Book, y.Seder, verses), true
	}},
	{"daf-yomi", "Daf Yomi", func(c Ctx) (string, bool) {
		d := observance.DafYomiFor(c.T)
		return fmt.Sprintf("%s %d (cycle %d)", d.Tractate, d.Daf, d.Cycle), true
	}},
	{"daf-weekly", "Daf-a-Week", func(c Ctx) (string, bool) {
		d := observance.DafWeeklyFor(c.T)
		return fmt.Sprintf("%s %d", d.Tractate, d.Daf), true
	}},
}

// ForDate returns all daily-learning readings for a Gregorian date.
// Cycles that have not yet begun or have no reading today are omitted.
func ForDate(t time.Time) []Reading {
	return ForDateIL(t, false)
}

// ForDateIL is ForDate with the Israel schedule flag (affects Pirkei
// Avot holiday skips).
func ForDateIL(t time.Time, il bool) []Reading {
	h := hebrew.GregorianToHebrew(hebrew.GregorianDate{Year: t.Year(), Month: int(t.Month()), Day: t.Day()})
	ctx := Ctx{T: t, H: h, IL: il}
	var out []Reading
	for _, c := range cycles {
		if details, ok := c.fn(ctx); ok {
			out = append(out, Reading{Cycle: c.id, Name: c.name, Details: details})
		}
	}
	return out
}

// CycleIDs lists the daily-learning cycle identifiers for --cycle filtering.
func CycleIDs() []string {
	ids := make([]string, len(cycles))
	for i, c := range cycles {
		ids[i] = c.id
	}
	return ids
}

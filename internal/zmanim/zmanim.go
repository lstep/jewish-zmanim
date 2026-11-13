// Package zmanim computes halachic times (zmanim) for a location and date.
// All degree-based events use the NOAA solar engine with zenith = 90+angle;
// halachic-hour times use configurable day-span bases (GRA, MGA, etc.).
package zmanim

import (
	"fmt"
	"sort"
	"time"

	"github.com/lstep/jewish-zmanim/internal/solar"
)

// Opinion selects the halachic-hour day-span base and nightfall/alos
// definitions used by derived times.
type Opinion struct {
	ID   string
	Name string
	// Day-span base:
	//   gra           : sunrise -> sunset
	//   mga-deg       : alosDeg -> tzeitDeg
	//   fixed         : (sunrise - BeforeMin) -> (sunset + AfterMin)
	//   ahavat-shalom : alos 16.1 -> tzais 3.8
	Base       string
	AlosDeg    float64
	TzeitDeg   float64
	BeforeMin  int
	AfterMin   int
	Misheyakir float64 // for completeness/docs
}

// Standard opinions.
var (
	GRA = Opinion{ID: "gra", Name: "Vilna Gaon (GRA)", Base: "gra",
		AlosDeg: 16.1, TzeitDeg: 8.5, Misheyakir: 10.2}
	MGA72 = Opinion{ID: "mga-72", Name: "Magen Avraham 72-minute",
		Base: "fixed", BeforeMin: 72, AfterMin: 72,
		AlosDeg: 16.1, TzeitDeg: 8.5, Misheyakir: 10.2}
	MGAdeg = Opinion{ID: "mga", Name: "Magen Avraham (degrees)",
		Base: "mga-deg", AlosDeg: 16.1, TzeitDeg: 8.5, Misheyakir: 10.2}
	AhavatShalom = Opinion{ID: "ahavat-shalom", Name: "Ahavat Shalom",
		Base: "ahavat-shalom", AlosDeg: 16.1, TzeitDeg: 3.8, Misheyakir: 10.2}
	AteretTorah = Opinion{ID: "ateret-torah", Name: "Ateret Torah",
		Base: "fixed", BeforeMin: 0, AfterMin: 0, AlosDeg: 16.1, TzeitDeg: 8.5}
)

// Opinions lists all named opinions.
func Opinions() []Opinion { return []Opinion{GRA, MGA72, MGAdeg, AhavatShalom, AteretTorah} }

// OpinionByID returns an opinion by ID.
func OpinionByID(id string) (Opinion, bool) {
	for _, o := range Opinions() {
		if o.ID == id {
			return o, true
		}
	}
	return Opinion{}, false
}

// Degree catalogs (documented opinions — see RESEARCH.md §2.4).
var (
	AlosDegs      = []float64{16.1, 19.5, 19.8, 18, 26, 16.9}
	MisheyakirDeg = []float64{7.65, 9.5, 10.2, 11, 11.5, 12.85}
	TzeitDegs     = []float64{3.7, 3.8, 4.42, 4.66, 4.8, 5.95, 6.45, 7.083, 7.65, 7.67, 8.5, 9.3, 9.5, 9.75, 10.2, 11, 12, 16.1, 18, 19.8, 26}
	TzeitMinAfter = []int{42, 50, 60, 72, 90, 96, 120}
)

const (
	ZenithSunrise = 90.8333 // 50' = 34' refraction + 16' semidiameter
)

// Day holds all computed solar crossings for one local date.
type Day struct {
	Place solar.Place
	Date  time.Time // local civil date (midnight ok)
	Op    Opinion

	// core crossings
	Sunrise, Sunset time.Time
	hasRise, hasSet bool

	// degree-based crossings: zenith -> time (zenith = 90+depression)
	morning map[float64]time.Time
	evening map[float64]time.Time

	// fixed-minute offsets
	fixedBefore, fixedAfter time.Time // sunrise/sunset shifted by opinion minutes

	err error
}

// Engine computes zmanim for a place and date.
type Engine struct {
	Place solar.Place
	Date  time.Time
	Op    Opinion
}

func NewEngine(p solar.Place, date time.Time, op Opinion) *Engine {
	return &Engine{Place: p, Date: date, Op: op}
}

// Compute builds the Day with all degree crossings for the catalogs plus
// the opinion's own alos/tzeit.
func (e *Engine) Compute() *Day {
	d := &Day{Place: e.Place, Op: e.Op, morning: map[float64]time.Time{}, evening: map[float64]time.Time{}}
	lt := e.Date.In(e.Place.Loc)
	d.Date = time.Date(lt.Year(), lt.Month(), lt.Day(), 0, 0, 0, 0, e.Place.Loc)

	sr, ss, err := solar.RiseSet(e.Place, d.Date, ZenithSunrise)
	if err == nil {
		d.Sunrise, d.Sunset, d.hasRise, d.hasSet = sr, ss, true, true
		d.fixedBefore = sr.Add(-time.Duration(e.Op.BeforeMin) * time.Minute)
		d.fixedAfter = ss.Add(time.Duration(e.Op.AfterMin) * time.Minute)
	}

	degs := append([]float64{}, AlosDegs...)
	degs = append(degs, MisheyakirDeg...)
	degs = append(degs, TzeitDegs...)
	degs = append(degs, e.Op.AlosDeg, e.Op.TzeitDeg, 3.8, 7.083, 8.5)
	seen := map[float64]bool{}
	for _, dep := range degs {
		if seen[dep] {
			continue
		}
		seen[dep] = true
		zen := 90 + dep
		if m, ok := morningTime(e.Place, d.Date, zen); ok {
			d.morning[dep] = m
		}
		if ev, ok := eveningTime(e.Place, d.Date, zen); ok {
			d.evening[dep] = ev
		}
	}
	return d
}

func morningTime(p solar.Place, date time.Time, zenith float64) (time.Time, bool) {
	sr, ss, err := solar.RiseSet(p, date, zenith)
	if err != nil {
		return time.Time{}, false
	}
	// morning event is the earlier of the pair
	if sr.Before(ss) {
		return sr, true
	}
	return ss, true
}

func eveningTime(p solar.Place, date time.Time, zenith float64) (time.Time, bool) {
	sr, ss, err := solar.RiseSet(p, date, zenith)
	if err != nil {
		return time.Time{}, false
	}
	if ss.After(sr) {
		return ss, true
	}
	return sr, true
}

// --- event accessors ---

// Alos returns dawn at the given depression angle.
func (d *Day) Alos(deg float64) (time.Time, bool) { t, ok := d.morning[deg]; return t, ok }

// Tzeit returns nightfall at the given depression angle.
func (d *Day) Tzeit(deg float64) (time.Time, bool) { t, ok := d.evening[deg]; return t, ok }

// Misheyakir returns the earliest tallit/tefillin time at depression deg.
func (d *Day) Misheyakir(deg float64) (time.Time, bool) { return d.Alos(deg) }

// Netzen/Schkiah.
func (d *Day) HasSunrise() bool { return d.hasRise }
func (d *Day) HasSunset() bool  { return d.hasSet }

// SunTimes returns sunrise and sunset.
func (d *Day) SunTimes() (time.Time, time.Time, bool) {
	return d.Sunrise, d.Sunset, d.hasRise && d.hasSet
}

// DayStart/DayEnd return the halachic day span per the opinion.
func (d *Day) DayStart() (time.Time, bool) {
	switch d.Op.Base {
	case "gra":
		return d.Sunrise, d.hasRise
	case "mga-deg":
		return d.Alos(d.Op.AlosDeg)
	case "fixed":
		return d.fixedBefore, d.hasRise
	case "ahavat-shalom":
		return d.Alos(d.Op.AlosDeg)
	}
	return time.Time{}, false
}

func (d *Day) DayEnd() (time.Time, bool) {
	switch d.Op.Base {
	case "gra":
		return d.Sunset, d.hasSet
	case "mga-deg":
		return d.Tzeit(d.Op.TzeitDeg)
	case "fixed":
		return d.fixedAfter, d.hasSet
	case "ahavat-shalom":
		return d.Tzeit(d.Op.TzeitDeg)
	}
	return time.Time{}, false
}

// HalachicHour returns the length of one halachic hour (1/12 day) for the
// opinion's day-span base.
func (d *Day) HalachicHour() (time.Duration, bool) {
	s, ok1 := d.DayStart()
	e, ok2 := d.DayEnd()
	if !ok1 || !ok2 || !e.After(s) {
		return 0, false
	}
	return e.Sub(s) / 12, true
}

// AtHours returns dayStart + n halachic hours.
func (d *Day) AtHours(n float64) (time.Time, bool) {
	h, ok := d.HalachicHour()
	if !ok {
		return time.Time{}, false
	}
	s, _ := d.DayStart()
	return s.Add(time.Duration(n * float64(h))), true
}

// --- Method registry ---

// Method describes one zman. It is the single source of truth for both
// computation and generated documentation.
type Method struct {
	ID       string
	Name     string
	Hebrew   string
	Category string // dawn|misheyakir|day|night|candle|derived
	Formula  string
	Variants []string
	Sources  string
	compute  func(*Day) (time.Time, bool)
}

// Methods returns the full registry.
func Methods() []*Method {
	m := []*Method{}
	add := func(id, name, heb, cat, formula, src string, fn func(*Day) (time.Time, bool)) {
		m = append(m, &Method{ID: id, Name: name, Hebrew: heb, Category: cat,
			Formula: formula, Sources: src, compute: fn})
	}

	// Core solar events.
	add("sunrise", "Sunrise (Netz)", "נץ החמה", "day",
		"solar zenith 90.833 deg (upper limb, refraction+semidiameter)",
		"NOAA/Meeus", func(d *Day) (time.Time, bool) {
			return d.Sunrise, d.hasRise
		})
	add("sunset", "Sunset (Shkiah)", "שקיעה", "day",
		"solar zenith 90.833 deg", "NOAA/Meeus", func(d *Day) (time.Time, bool) {
			return d.Sunset, d.hasSet
		})
	add("solar-noon", "Solar Noon (Chatzot haShmesh)", "חצות היום", "day",
		"local apparent solar noon", "NOAA/Meeus", func(d *Day) (time.Time, bool) {
			sn, err := solar.SolarNoon(d.Place, d.Date)
			return sn, err == nil
		})

	// Alos variants.
	alosNames := map[float64]string{16.1: "Alos 16.1 deg (~72 min)", 19.5: "Alos 19.5 deg (~90 min)",
		19.8: "Alos 19.8 deg", 18: "Alos 18 deg", 26: "Alos 26 deg", 16.9: "Alos 16.9 deg (Baal Hatanya)"}
	for _, deg := range AlosDegs {
		deg := deg
		add(fmt.Sprintf("alos-%.4g", deg), alosNames[deg], "עלות השחר", "dawn",
			fmt.Sprintf("sun %0.4g deg below horizon (zenith %0.4g)", deg, 90+deg),
			"KosherJava catalog", func(d *Day) (time.Time, bool) { return d.Alos(deg) })
	}
	for _, min := range []int{60, 72, 90, 96, 120} {
		min := min
		add(fmt.Sprintf("alos-%dmin", min), fmt.Sprintf("Alos %d min before sunrise", min),
			"עלות השחר", "dawn", fmt.Sprintf("sunrise minus %d minutes", min),
			"fixed-minute custom", func(d *Day) (time.Time, bool) {
				return d.Sunrise.Add(-time.Duration(min) * time.Minute), d.hasRise
			})
	}

	// Misheyakir.
	for _, deg := range MisheyakirDeg {
		deg := deg
		add(fmt.Sprintf("misheyakir-%.4g", deg), fmt.Sprintf("Misheyakir %.4g deg", deg),
			"משיכיר", "misheyakir", fmt.Sprintf("sun %0.4g deg below horizon", deg),
			"KosherJava catalog", func(d *Day) (time.Time, bool) { return d.Misheyakir(deg) })
	}

	// Tzeit degree variants.
	tzNames := map[float64]string{7.083: "Tzeit 7.083 deg (3 medium stars)", 8.5: "Tzeit 8.5 deg (3 small stars)",
		3.8: "Tzeit 3.8 deg (Ahavat Shalom)", 6.45: "Tzeit 6.45 deg (Tukatzinsky)",
		5.95: "Tzeit 5.95 deg", 7.65: "Tzeit 7.65 deg", 7.67: "Tzeit 7.67 deg"}
	for _, deg := range TzeitDegs {
		deg := deg
		name := tzNames[deg]
		if name == "" {
			name = fmt.Sprintf("Tzeit %0.4g deg", deg)
		}
		add(fmt.Sprintf("tzeit-%.4g", deg), name, "צאת הכוכבים", "night",
			fmt.Sprintf("sun %0.4g deg below horizon (zenith %0.4g)", deg, 90+deg),
			"KosherJava catalog", func(d *Day) (time.Time, bool) { return d.Tzeit(deg) })
	}
	// Tzeit fixed minutes after sunset.
	for _, min := range TzeitMinAfter {
		min := min
		add(fmt.Sprintf("tzeit-%dmin", min), fmt.Sprintf("Tzeit %d min after sunset", min),
			"צאת הכוכבים", "night", fmt.Sprintf("sunset + %d minutes", min),
			"fixed-minute custom", func(d *Day) (time.Time, bool) {
				return d.Sunset.Add(time.Duration(min) * time.Minute), d.hasSet
			})
	}
	// Rabbeinu Tam: 72 min or 4 mil after sunset.
	add("tzeit-rabbeinu-tam", "Tzeit Rabbeinu Tam (72 min / 4 mil)", "צאת הכוכבים", "night",
		"sunset + 72 minutes (4 mil; stricter)", "Shitufei Yeshu'ot",
		func(d *Day) (time.Time, bool) {
			return d.Sunset.Add(72 * time.Minute), d.hasSet
		})

	// Halachic-hour derived times (per opinion bases: GRA + MGA72 shown as
	// separate methods; the active opinion's values appear in 'day' output).
	derived := []struct {
		id, name, heb, formula string
		hours                  float64
	}{
		{"sof-zman-shema", "Sof Zman Shema", "סוף זמן קריאת שמע", "3 halachic hours", 3},
		{"sof-zman-tefila", "Sof Zman Tefilla", "סוף זמן תפילה", "4 halachic hours", 4},
		{"chatzot", "Chatzot", "חצות", "6 halachic hours", 6},
		{"mincha-gedola", "Mincha Gedola", "מנחה גדולה", "6.5 halachic hours", 6.5},
		{"mincha-ketana", "Mincha Ketana", "מנחה קטנה", "9.5 halachic hours", 9.5},
		{"plag", "Plag HaMincha", "פלג המנחה", "10.75 halachic hours", 10.75},
	}
	for _, dv := range derived {
		dv := dv
		add(dv.id, dv.name, dv.heb, "derived", dv.formula, "Shulchan Aruch OC 233",
			func(d *Day) (time.Time, bool) { return d.AtHours(dv.hours) })
	}

	// Candle lighting / havdalah helpers (offsets applied to shkiah/tzeit).
	add("candle-lighting-18", "Candle lighting 18 min before sunset", "הדלקת נרות", "candle",
		"shkiah - 18 minutes", "common custom", func(d *Day) (time.Time, bool) {
			return d.Sunset.Add(-18 * time.Minute), d.hasSet
		})
	add("candle-lighting-40", "Candle lighting 40 min before sunset", "הדלקת נרות", "candle",
		"shkiah - 40 minutes (Jerusalem custom)", "Minchat Yitzchak",
		func(d *Day) (time.Time, bool) {
			return d.Sunset.Add(-40 * time.Minute), d.hasSet
		})
	add("havdalah", "Havdalah (tzeit + 10 min)", "הבדלה", "night",
		"chosen tzeit + ~10 min tosefet", "common custom", func(d *Day) (time.Time, bool) {
			t, ok := d.Tzeit(d.Op.TzeitDeg)
			return t.Add(10 * time.Minute), ok
		})

	return m
}

var registry = func() []*Method {
	ms := Methods()
	sort.Slice(ms, func(i, j int) bool { return ms[i].ID < ms[j].ID })
	return ms
}()

// Registry returns all methods sorted by ID.
func Registry() []*Method { return registry }

// MethodByID finds a method by ID.
func MethodByID(id string) (*Method, bool) {
	for _, m := range registry {
		if m.ID == id {
			return m, true
		}
	}
	return nil, false
}

// ComputeMethod evaluates one method on a computed day.
func ComputeMethod(d *Day, id string) (time.Time, bool) {
	m, ok := MethodByID(id)
	if !ok {
		return time.Time{}, false
	}
	return m.compute(d)
}

// DaySummary returns a map id->RFC3339 time for all methods that occur.
func DaySummary(d *Day) map[string]string {
	out := map[string]string{}
	for _, m := range registry {
		if t, ok := m.compute(d); ok {
			out[m.ID] = t.Format(time.RFC3339)
		}
	}
	return out
}

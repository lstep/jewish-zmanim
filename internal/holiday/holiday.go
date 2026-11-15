// Package holiday computes the Hebrew festival/fast calendar: which
// observances fall on which Hebrew dates, Israel vs Diaspora rules,
// Shabbat postponements, and halachic times (candle lighting, fast
// boundaries) via the zmanim engine.
package holiday

import (
	"strconv"
	"time"

	"github.com/lstep/jewish-zmanim/internal/hebrew"
	"github.com/lstep/jewish-zmanim/internal/solar"
	"github.com/lstep/jewish-zmanim/internal/zmanim"
)

// Kind classifies an observance.
type Kind int

const (
	YomTov         Kind = iota // festival day(s), work forbidden
	Fast                       // fast day
	MinorFestival              // Purim, Chanukah, Tu BiShvat, etc.
	RoshChodesh                // new month
	SpecialShabbat             // Shekalim/Zachor/Parah/HaChodesh/HaGadol/Shuva/Chazon/Nachamu
	Modern                     // modern Israeli days etc.
)

// TimeRule selects how an observance's start/end halachic times are
// computed by Times.
type TimeRule string

const (
	TimeRuleYomTov    TimeRule = "yomtov"     // candle erev shkiah-offset; ends tzeit
	TimeRuleFastMinor TimeRule = "fast-minor" // alos 16.1 -> tzeit 7.083
	TimeRuleFastMajor TimeRule = "fast-major" // shkiah eve -> tzeit (Yom Kippur style)
	TimeRuleMinor     TimeRule = "minor"      // informational, no halachic day boundary
	TimeRuleChanukah  TimeRule = "chanukah"   // candles at nightfall each evening
)

// Observance is one calendar observance within a Hebrew year.
type Observance struct {
	Name         string
	Hebrew       string
	Kind         Kind
	Dates        []hebrew.Date // Hebrew dates of the observance (day 1 first)
	DiasporaOnly bool          // only listed when diaspora=true
	IsraelOnly   bool
	// TimeRule selects how start/end times are computed:
	TimeRule TimeRule
	// EveIsYomTov marks a second-day Yom Tov whose erev is itself Yom Tov
	// in a *different* observance (diaspora Shavuot II, Simchat Torah):
	// candle lighting follows the prior day's tzeit rather than the
	// regular erev shkiah offset. Consecutive Yom Tov days inside one
	// observance (Rosh Hashanah) are detected from Dates directly.
	EveIsYomTov bool
}

func d(y, m, day int) hebrew.Date { return hebrew.Date{Year: y, Month: m, Day: day} }

func in(y, m int, days []int) []hebrew.Date {
	out := make([]hebrew.Date, len(days))
	for i, dd := range days {
		out[i] = d(y, m, dd)
	}
	return out
}

// isShabbatH returns whether Hebrew date falls on Shabbat.
func isShabbatH(h hebrew.Date) bool {
	abs, ok := hebrew.ToAbsolute(h)
	return ok && hebrew.IsShabbat(abs)
}

// addFast appends a fast observance, applying the Shabbat-postponement
// rules (most fasts move to Sunday; Ta'anit Esther/Bechorot move to
// Thursday). Returns the effective fast date.
func fastDate(y, m, day int, moveEarly bool) hebrew.Date {
	f := d(y, m, day)
	if !isShabbatH(f) {
		return f
	}
	if moveEarly {
		// Thursday before (2 days earlier).
		abs, _ := hebrew.ToAbsolute(f)
		return hebrew.FromAbsolute(abs - 2)
	}
	abs, _ := hebrew.ToAbsolute(f)
	return hebrew.FromAbsolute(abs + 1) // Sunday
}

// Days returns all observances of Hebrew year y. diaspora controls
// one-vs-two-day Yom Tov rules.
func Days(y int, diaspora bool) []Observance {
	var out []Observance
	add := func(name, heb string, k Kind, dates []hebrew.Date, rule TimeRule) {
		out = append(out, Observance{Name: name, Hebrew: heb, Kind: k, Dates: dates, TimeRule: rule})
	}

	// --- Tishri ---
	add("Rosh Hashanah", "ראש השנה", YomTov, in(y, 7, []int{1, 2}), TimeRuleYomTov)
	// Fast of Gedaliah 3 Tishri (not Shabbat).
	add("Fast of Gedaliah", "צום גדליה", Fast, []hebrew.Date{fastDate(y, 7, 3, false)}, TimeRuleFastMinor)
	// Yom Kippur 10 Tishri.
	add("Yom Kippur", "יום כיפור", Fast, in(y, 7, []int{10}), TimeRuleFastMajor)
	// Sukkot 15-21 Tishri everywhere (15 = YT I, 16-21 = chol hamoed).
	for i, dd := range []int{15, 16, 17, 18, 19, 20, 21} {
		name, kind, rule := "Chol Hamoed Sukkot", MinorFestival, TimeRuleMinor
		if i == 0 {
			name, kind, rule = "Sukkot I", YomTov, TimeRuleYomTov
		}
		add(name, "סוכות", kind, []hebrew.Date{d(y, 7, dd)}, rule)
	}
	// Shemini Atzeret 22 Tishri (YT everywhere; Simchat Torah same day
	// in Israel, next day 23 in diaspora).
	add("Shemini Atzeret", "שמיני עצרת", YomTov, in(y, 7, []int{22}), TimeRuleYomTov)
	if diaspora {
		add("Simchat Torah", "שמחת תורה", YomTov, in(y, 7, []int{23}), TimeRuleYomTov)
		out[len(out)-1].EveIsYomTov = true
	} else {
		// Israel: Simchat Torah is combined with Shemini Atzeret on 22.
		out[len(out)-1].Name = "Shemini Atzeret / Simchat Torah"
		out[len(out)-1].Hebrew = "שמיני עצרת / שמחת תורה"
	}
	// Hoshana Rabbah 21 Tishri.
	add("Hoshana Rabbah", "הושענא רבה", MinorFestival, in(y, 7, []int{21}), TimeRuleMinor)

	// --- Cheshvan/Kislev/Tevet ---
	// Chanukah 25 Kislev + 7 (may extend into Tevet).
	var chanukah []hebrew.Date
	for i := 0; i < 8; i++ {
		abs, _ := hebrew.ToAbsolute(d(y, 9, 25))
		chanukah = append(chanukah, hebrew.FromAbsolute(abs+i))
	}
	add("Chanukah", "חנוכה", MinorFestival, chanukah, TimeRuleChanukah)
	// Asara B'Tevet 10 Tevet (not Shabbat).
	add("Asara B'Tevet", "עשרה בטבת", Fast, []hebrew.Date{fastDate(y, 10, 10, false)}, TimeRuleFastMinor)

	// --- Shvat ---
	add("Tu BiShvat", "ט״ו בשבט", MinorFestival, in(y, 11, []int{15}), TimeRuleMinor)

	// --- Adar (leap: Adar II=13) ---
	adar := 12
	if hebrew.IsLeap(y) {
		adar = 13
	}
	add("Ta'anit Esther", "תענית אסתר", Fast, []hebrew.Date{fastDate(y, adar, 13, true)}, TimeRuleFastMinor)
	add("Purim", "פורים", MinorFestival, in(y, adar, []int{14}), TimeRuleMinor)
	add("Shushan Purim", "שושן פורים", MinorFestival, in(y, adar, []int{15}), TimeRuleMinor)

	// --- Nisan ---
	// Pesach: Israel 15-21 Nisan (YT 15, chol 16-20, YT 21);
	// Diaspora adds 22 Nisan.
	pesachDays := []int{15, 16, 17, 18, 19, 20, 21}
	if diaspora {
		pesachDays = append(pesachDays, 22)
	}
	for i, dd := range pesachDays {
		kind := MinorFestival
		name := "Chol Hamoed Pesach"
		rule := TimeRuleMinor
		if i == 0 {
			kind, name, rule = YomTov, "Pesach I", TimeRuleYomTov
		} else if i == len(pesachDays)-1 {
			kind, name, rule = YomTov, "Pesach VII", TimeRuleYomTov
		}
		add(name, "פסח", kind, []hebrew.Date{d(y, 1, dd)}, rule)
	}

	// --- Iyar ---
	add("Pesach Sheni", "פסח שני", MinorFestival, in(y, 2, []int{14}), TimeRuleMinor)
	add("Lag BaOmer", "ל״ג בעומר", MinorFestival, in(y, 2, []int{18}), TimeRuleMinor)

	// --- Sivan ---
	shavuotDays := []int{6}
	if diaspora {
		shavuotDays = append(shavuotDays, 7)
	}
	for i, dd := range shavuotDays {
		name := "Shavuot"
		if i > 0 {
			name = "Shavuot II"
		}
		add(name, "שבועות", YomTov, []hebrew.Date{d(y, 3, dd)}, TimeRuleYomTov)
		if i > 0 {
			out[len(out)-1].EveIsYomTov = true
		}
	}

	// --- Tammuz/Av ---
	// 17 Tammuz fast (not Shabbat).
	add("17 Tammuz", "י״ז בתמוז", Fast, []hebrew.Date{fastDate(y, 4, 17, false)}, TimeRuleFastMinor)
	// Tisha B'Av: 9 Av; if 9 Av is Shabbat, observed 10 Av.
	ta := d(y, 5, 9)
	if isShabbatH(ta) {
		abs, _ := hebrew.ToAbsolute(ta)
		ta = hebrew.FromAbsolute(abs + 1)
	}
	add("Tisha B'Av", "תשעה באב", Fast, []hebrew.Date{ta}, TimeRuleFastMajor)

	// --- Elul ---
	// Selichot marker: Ashkenaz starts 25 Elul (informational).
	add("Selichot", "סליחות", Modern, in(y, 6, []int{25}), TimeRuleMinor)

	// --- Special Shabbatot (Megillah 3-4) ---
	// Saturday navigation on absolute days.
	satOnOrBefore := func(h hebrew.Date) hebrew.Date {
		abs, ok := hebrew.ToAbsolute(h)
		if !ok {
			return h
		}
		for !hebrew.IsShabbat(abs) {
			abs--
		}
		return hebrew.FromAbsolute(abs)
	}
	satBefore := func(h hebrew.Date) hebrew.Date {
		abs, ok := hebrew.ToAbsolute(h)
		if !ok {
			return h
		}
		abs--
		for !hebrew.IsShabbat(abs) {
			abs--
		}
		return hebrew.FromAbsolute(abs)
	}
	satAfter := func(h hebrew.Date) hebrew.Date {
		abs, ok := hebrew.ToAbsolute(h)
		if !ok {
			return h
		}
		abs++
		for !hebrew.IsShabbat(abs) {
			abs++
		}
		return hebrew.FromAbsolute(abs)
	}
	adarM := 12
	if hebrew.IsLeap(y) {
		adarM = 13
	}
	// Shekalim: Shabbat of Rosh Chodesh Adar (Adar II in leap years).
	add("Shabbat Shekalim", "שבת שקלים", SpecialShabbat,
		[]hebrew.Date{satOnOrBefore(d(y, adarM, 1))}, TimeRuleMinor)
	// Zachor: Shabbat before Purim (14 Adar[II]).
	add("Shabbat Zachor", "שבת זכור", SpecialShabbat,
		[]hebrew.Date{satBefore(d(y, adarM, 14))}, TimeRuleMinor)
	// HaChodesh: Shabbat of Rosh Chodesh Nisan.
	hachodesh := satOnOrBefore(d(y, 1, 1))
	add("Shabbat HaChodesh", "שבת החדש", SpecialShabbat, []hebrew.Date{hachodesh}, TimeRuleMinor)
	// Parah: Shabbat before Shabbat HaChodesh.
	if abs, ok := hebrew.ToAbsolute(hachodesh); ok {
		add("Shabbat Parah", "שבת פרה", SpecialShabbat,
			[]hebrew.Date{hebrew.FromAbsolute(abs - 7)}, TimeRuleMinor)
	}
	// HaGadol: Shabbat before Pesach (14 Nisan).
	add("Shabbat HaGadol", "שבת הגדול", SpecialShabbat,
		[]hebrew.Date{satBefore(d(y, 1, 14))}, TimeRuleMinor)
	// Shuva: first Shabbat after Rosh Hashanah (after 2 Tishri).
	add("Shabbat Shuva", "שבת שובה", SpecialShabbat,
		[]hebrew.Date{satAfter(d(y, 7, 2))}, TimeRuleMinor)
	// Chazon: Shabbat before Tisha B'Av (on/before 8 Av).
	add("Shabbat Chazon", "שבת חזון", SpecialShabbat,
		[]hebrew.Date{satOnOrBefore(d(y, 5, 8))}, TimeRuleMinor)
	// Nachamu: Shabbat after Tisha B'Av (after 9 Av).
	add("Shabbat Nachamu", "שבת נחמו", SpecialShabbat,
		[]hebrew.Date{satAfter(d(y, 5, 9))}, TimeRuleMinor)

	// --- Rosh Chodesh of next year (informational, belongs to next cycle
	// but commonly listed): skip - CLI shows per-month.

	return out
}

// TimedEvent is a halachic time within an observance.
type TimedEvent struct {
	Name string
	At   time.Time
	Date hebrew.Date // Hebrew date the event belongs to
}

// Times computes halachic times for an observance at a place. Each
// Hebrew date is anchored at civil noon in the place's timezone for
// solar computation.
func Times(o Observance, place solar.Place, opinion zmanim.Opinion) []TimedEvent {

	dayFn := func(h hebrew.Date) *zmanim.Day {
		g, ok := hebrew.HebrewToGregorian(h)
		if !ok {
			return &zmanim.Day{}
		}
		ct := time.Date(g.Year, time.Month(g.Month), g.Day, 12, 0, 0, 0, place.Loc)
		return zmanim.NewEngine(place, ct, opinion).Compute()
	}

	var ev []TimedEvent
	add := func(name string, t time.Time, ok bool, hd hebrew.Date) {
		if ok {
			ev = append(ev, TimedEvent{name, t, hd})
		}
	}

	switch o.TimeRule {
	case TimeRuleYomTov:
		// Absolute days that are themselves Yom Tov in this observance;
		// a date whose erev is one of them is a second-day Yom Tov.
		ytSet := map[int]bool{}
		for _, hd := range o.Dates {
			if a, ok := hebrew.ToAbsolute(hd); ok {
				ytSet[a] = true
			}
		}
		for _, hd := range o.Dates {
			day := dayFn(hd)
			// Candle lighting erev: previous day's shkiah - offset.
			abs, _ := hebrew.ToAbsolute(hd)
			eve := hebrew.FromAbsolute(abs - 1)
			eveDay := dayFn(eve)
			if o.EveIsYomTov || ytSet[abs-1] {
				// Erev is itself Yom Tov: candles once day 1 has ended.
				if t, ok := eveDay.Tzeit(opinion.TzeitDeg); ok {
					add("candle-lighting", t, true, hd)
				}
			} else if _, ss, ok := eveDay.SunTimes(); ok {
				off := 18
				if place.Lat > 31 && place.Lat < 32.5 && place.Lon > 34 && place.Lon < 36 {
					off = 40 // Jerusalem custom
				}
				add("candle-lighting", ss.Add(-time.Duration(off)*time.Minute), true, hd)
			}
			// End of Yom Tov = tzeit of the day.
			if t, ok := day.Tzeit(opinion.TzeitDeg); ok {
				add("tzeit (end of YT)", t, true, hd)
			}
		}
	case TimeRuleFastMinor:
		for _, hd := range o.Dates {
			day := dayFn(hd)
			if t, ok := day.Alos(16.1); ok {
				ev = append(ev, TimedEvent{"start (alos 16.1)", t, hd})
			}
			if t, ok := day.Tzeit(7.083); ok {
				ev = append(ev, TimedEvent{"end (tzeit 7.083)", t, hd})
			}
		}
	case TimeRuleFastMajor:
		for _, hd := range o.Dates {
			day := dayFn(hd)
			// Fast begins previous evening at shkiah.
			abs, _ := hebrew.ToAbsolute(hd)
			eve := hebrew.FromAbsolute(abs - 1)
			eveDay := dayFn(eve)
			if _, ss, ok := eveDay.SunTimes(); ok {
				ev = append(ev, TimedEvent{"start (shkiah eve)", ss, hd})
			}
			if t, ok := day.Tzeit(opinion.TzeitDeg); ok {
				ev = append(ev, TimedEvent{"end (tzeit)", t, hd})
			}
		}
	case TimeRuleChanukah:
		for i, hd := range o.Dates {
			day := dayFn(hd)
			if _, ss, ok := day.SunTimes(); ok {
				ev = append(ev, TimedEvent{"candle-lighting night " + strconv.Itoa(i+1), ss.Add(-18 * time.Minute), hd})
			}
		}
	}
	return ev
}

package holiday

import (
	"strconv"
	"testing"
	"time"

	"github.com/lstep/jewish-zmanim/internal/hebrew"
	"github.com/lstep/jewish-zmanim/internal/solar"
	"github.com/lstep/jewish-zmanim/internal/zmanim"
)

func find(obs []Observance, name string) *Observance {
	for i := range obs {
		if obs[i].Name == name {
			return &obs[i]
		}
	}
	return nil
}

func TestPesach5784(t *testing.T) {
	// Pesach 5784: 15 Nisan = Apr 23 2024; Israel 7 days, diaspora 8.
	il := Days(5784, false)
	di := Days(5784, true)
	p1 := find(il, "Pesach I")
	if p1 == nil || p1.Dates[0] != (hebrew.Date{Year: 5784, Month: 1, Day: 15}) {
		t.Fatalf("Pesach I Israel: %+v", p1)
	}
	if len(p1.Dates) != 1 {
		t.Fatal("each observance should be single-date")
	}
	// count pesach-related entries
	count := func(o []Observance) int {
		n := 0
		for _, x := range o {
			if x.Name == "Pesach I" || x.Name == "Pesach VII" || x.Name == "Chol Hamoed Pesach" {
				n++
			}
		}
		return n
	}
	if count(il) != 7 || count(di) != 8 {
		t.Fatalf("pesach days il=%d di=%d", count(il), count(di))
	}
	// Last day should be YomTov.
	var last *Observance
	for i := range il {
		if il[i].Name == "Pesach VII" {
			last = &il[i]
		}
	}
	if last == nil || last.Kind != YomTov {
		t.Fatal("Pesach VII should be YomTov")
	}
}

func TestSukkotIsraelDiaspora(t *testing.T) {
	il := Days(5784, false)
	di := Days(5784, true)
	if find(il, "Simchat Torah") != nil {
		t.Fatal("Israel should not have separate Simchat Torah")
	}
	if find(di, "Simchat Torah") == nil {
		t.Fatal("diaspora needs Simchat Torah")
	}
	sa := find(il, "Shemini Atzeret / Simchat Torah")
	if sa == nil || sa.Dates[0] != (hebrew.Date{Year: 5784, Month: 7, Day: 22}) {
		t.Fatalf("Israel SA/ST: %+v", sa)
	}
}

func TestFastPostponement(t *testing.T) {
	// 17 Tammuz 5784 = July 21 2024 (Sunday) -> stays.
	// Find a year where a fast hits Shabbat: 10 Tevet 5784?
	// Just verify fastDate logic indirectly: Tisha B'Av never on Shabbat date.
	for y := 5780; y <= 5790; y++ {
		for _, o := range Days(y, false) {
			if o.Kind == Fast && o.Name == "Tisha B'Av" {
				if isShabbatH(o.Dates[0]) {
					t.Fatalf("Tisha B'Av %d on Shabbat", y)
				}
			}
		}
	}
}

func TestTimes(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Jerusalem")
	if err != nil {
		t.Fatalf("tz: %v", err)
	}
	p := solar.Place{Lat: 31.7683, Lon: 35.2137, Loc: loc}
	op, _ := zmanim.OpinionByID("gra")

	dayOf := func(h hebrew.Date) *zmanim.Day {
		g, ok := hebrew.HebrewToGregorian(h)
		if !ok {
			t.Fatalf("bad hebrew date %+v", h)
		}
		return zmanim.NewEngine(p, time.Date(g.Year, time.Month(g.Month), g.Day, 12, 0, 0, 0, loc), op).Compute()
	}
	eveOf := func(h hebrew.Date) hebrew.Date {
		abs, _ := hebrew.ToAbsolute(h)
		return hebrew.FromAbsolute(abs - 1)
	}
	sun := func(h hebrew.Date) time.Time {
		_, ss, ok := dayOf(h).SunTimes()
		if !ok {
			t.Fatalf("no sunset for %+v", h)
		}
		return ss
	}
	type want struct {
		name string
		at   time.Time
		date hebrew.Date
	}
	check := func(o Observance, wants []want) []TimedEvent {
		t.Helper()
		ev := Times(o, p, op)
		if len(ev) != len(wants) {
			t.Fatalf("%s: got %d events %+v, want %d", o.Name, len(ev), ev, len(wants))
		}
		for i, w := range wants {
			if ev[i].Name != w.name || !ev[i].At.Equal(w.at) || ev[i].Date != w.date {
				t.Errorf("%s event %d = %+v, want name=%q at=%v date=%v",
					o.Name, i, ev[i], w.name, w.at, w.date)
			}
		}
		return ev
	}
	// golden pins absolute civil times (Jerusalem, gra) so date-boundary
	// mistakes cannot hide behind the shared helpers above.
	golden := func(ev []TimedEvent, idx int, civilHHMM string) {
		t.Helper()
		if got := ev[idx].At.Format("2006-01-02 15:04"); got != civilHHMM {
			t.Errorf("event %d civil time = %s, want %s", idx, got, civilHHMM)
		}
	}

	// Yom Tov: candle = eve shkiah - 40min (Jerusalem custom), end = tzeit.
	hd := hebrew.Date{Year: 5784, Month: 1, Day: 15} // 15 Nisan = Apr 23 2024
	eve := eveOf(hd)
	ssEve := sun(eve)
	tz, _ := dayOf(hd).Tzeit(op.TzeitDeg)
	evs := check(Observance{Name: "Pesach I", Kind: YomTov, TimeRule: TimeRuleYomTov, Dates: []hebrew.Date{hd}},
		[]want{
			{"candle-lighting", ssEve.Add(-40 * time.Minute), hd},
			{"tzeit (end of YT)", tz, hd},
		})
	golden(evs, 0, "2024-04-22 18:31")
	golden(evs, 1, "2024-04-23 19:50")

	// Fast-major: start = eve shkiah, end = tzeit.
	hd = hebrew.Date{Year: 5784, Month: 7, Day: 10} // 10 Tishri, Yom Kippur
	eve = eveOf(hd)
	ssEve = sun(eve)
	tz, _ = dayOf(hd).Tzeit(op.TzeitDeg)
	evs = check(Observance{Name: "Yom Kippur", Kind: Fast, TimeRule: TimeRuleFastMajor, Dates: []hebrew.Date{hd}},
		[]want{
			{"start (shkiah eve)", ssEve, hd},
			{"end (tzeit)", tz, hd},
		})
	golden(evs, 0, "2023-09-24 18:36")
	golden(evs, 1, "2023-09-25 19:10")

	// Fast-minor: alos 16.1 -> tzeit 7.083, both on the fast day.
	hd = hebrew.Date{Year: 5784, Month: 4, Day: 17} // 17 Tammuz = Jul 23 2024
	alos, _ := dayOf(hd).Alos(16.1)
	tz, _ = dayOf(hd).Tzeit(7.083)
	evs = check(Observance{Name: "17 Tammuz", Kind: Fast, TimeRule: TimeRuleFastMinor, Dates: []hebrew.Date{hd}},
		[]want{
			{"start (alos 16.1)", alos, hd},
			{"end (tzeit 7.083)", tz, hd},
		})
	golden(evs, 0, "2024-07-23 04:24")
	golden(evs, 1, "2024-07-23 20:15")

	// Chanukah: candle each evening = that day's shkiah - 18min.
	var dates []hebrew.Date
	var wants []want
	abs0, _ := hebrew.ToAbsolute(hebrew.Date{Year: 5784, Month: 9, Day: 25})
	for i := 0; i < 8; i++ {
		h := hebrew.FromAbsolute(abs0 + i)
		dates = append(dates, h)
		wants = append(wants, want{"candle-lighting night " + strconv.Itoa(i+1), sun(h).Add(-18 * time.Minute), h})
	}
	evs = check(Observance{Name: "Chanukah", Kind: MinorFestival, TimeRule: TimeRuleChanukah, Dates: dates}, wants)
	golden(evs, 0, "2023-12-08 16:17")

	// Second-day Yom Tov (EveIsYomTov): candle = prior day's tzeit,
	// not the regular erev shkiah offset. Shavuot II 5784 = 7 Sivan
	// (Jun 13); eve = Shavuot I (Jun 12) whose tzeit ends 20:26.
	hd = hebrew.Date{Year: 5784, Month: 3, Day: 7}
	eve = eveOf(hd)
	eveTz, _ := dayOf(eve).Tzeit(op.TzeitDeg)
	tz, _ = dayOf(hd).Tzeit(op.TzeitDeg)
	evs = check(Observance{Name: "Shavuot II", Kind: YomTov, TimeRule: TimeRuleYomTov,
		Dates: []hebrew.Date{hd}, EveIsYomTov: true},
		[]want{
			{"candle-lighting", eveTz, hd},
			{"tzeit (end of YT)", tz, hd},
		})
	golden(evs, 0, "2024-06-12 20:26")

	// Rosh Hashanah (one observance, Dates {1,2} Tishri): day 1 candle
	// is the regular erev offset; day 2 candle follows day 1's tzeit
	// (Yom Tov sheni cannot be prepared on day 1 — RESEARCH.md §2.4).
	rh1 := hebrew.Date{Year: 5784, Month: 7, Day: 1}
	rh2 := hebrew.Date{Year: 5784, Month: 7, Day: 2}
	eve = eveOf(rh1)
	ssEve = sun(eve)
	tz1, _ := dayOf(rh1).Tzeit(op.TzeitDeg)
	tz2, _ := dayOf(rh2).Tzeit(op.TzeitDeg)
	evs = check(Observance{Name: "Rosh Hashanah", Kind: YomTov, TimeRule: TimeRuleYomTov,
		Dates: []hebrew.Date{rh1, rh2}},
		[]want{
			{"candle-lighting", ssEve.Add(-40 * time.Minute), rh1},
			{"tzeit (end of YT)", tz1, rh1},
			{"candle-lighting", tz1, rh2}, // day-2 candle = day-1 tzeit
			{"tzeit (end of YT)", tz2, rh2},
		})
	golden(evs, 0, "2023-09-15 18:08")
	golden(evs, 2, "2023-09-16 19:23")
}

func TestEveIsYomTovFlags(t *testing.T) {
	flagged := func(obs []Observance, name string) bool {
		for _, o := range obs {
			if o.Name == name {
				return o.EveIsYomTov
			}
		}
		t.Fatalf("%s not found", name)
		return false
	}
	di := Days(5784, true)
	if !flagged(di, "Shavuot II") || !flagged(di, "Simchat Torah") {
		t.Fatal("diaspora second-day Yom Tov must set EveIsYomTov")
	}
	il := Days(5784, false)
	for _, name := range []string{"Shavuot", "Shemini Atzeret / Simchat Torah", "Rosh Hashanah", "Pesach VII"} {
		if flagged(il, name) {
			t.Fatalf("%s must not set EveIsYomTov", name)
		}
	}
}

func TestDaysTimeRulesValid(t *testing.T) {
	valid := map[TimeRule]bool{
		TimeRuleYomTov: true, TimeRuleFastMinor: true, TimeRuleFastMajor: true,
		TimeRuleMinor: true, TimeRuleChanukah: true,
	}
	for _, y := range []int{5780, 5784, 5785, 5788} {
		for _, o := range append(Days(y, false), Days(y, true)...) {
			if !valid[o.TimeRule] {
				t.Errorf("%s %d: unknown TimeRule %q", o.Name, y, o.TimeRule)
			}
		}
	}
}

package holiday

import (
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
	check := func(o Observance, wants []want) {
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
	}

	// Yom Tov: candle = eve shkiah - 40min (Jerusalem custom), end = tzeit.
	hd := hebrew.Date{Year: 5784, Month: 1, Day: 15} // 15 Nisan
	eve := eveOf(hd)
	ssEve := sun(eve)
	tz, _ := dayOf(hd).Tzeit(op.TzeitDeg)
	check(Observance{Name: "Pesach I", Kind: YomTov, TimeRule: "yomtov", Dates: []hebrew.Date{hd}},
		[]want{
			{"candle-lighting", ssEve.Add(-40 * time.Minute), hd},
			{"tzeit (end of YT)", tz, hd},
		})

	// Fast-major: start = eve shkiah, end = tzeit.
	hd = hebrew.Date{Year: 5784, Month: 7, Day: 3} // 3 Tishri, Tzom Gedaliah
	eve = eveOf(hd)
	ssEve = sun(eve)
	tz, _ = dayOf(hd).Tzeit(op.TzeitDeg)
	check(Observance{Name: "Tzom Gedaliah", Kind: Fast, TimeRule: "fast-major", Dates: []hebrew.Date{hd}},
		[]want{
			{"start (shkiah eve)", ssEve, hd},
			{"end (tzeit)", tz, hd},
		})

	// Fast-minor: alos 16.1 -> tzeit 7.083, both on the fast day.
	hd = hebrew.Date{Year: 5784, Month: 4, Day: 17} // 17 Tammuz
	alos, _ := dayOf(hd).Alos(16.1)
	tz, _ = dayOf(hd).Tzeit(7.083)
	check(Observance{Name: "Tzom Tammuz", Kind: Fast, TimeRule: "fast-minor", Dates: []hebrew.Date{hd}},
		[]want{
			{"start (alos 16.1)", alos, hd},
			{"end (tzeit 7.083)", tz, hd},
		})

	// Chanukah: candle each evening = that day's shkiah - 18min.
	var dates []hebrew.Date
	var wants []want
	abs0, _ := hebrew.ToAbsolute(hebrew.Date{Year: 5784, Month: 9, Day: 25})
	for i := 0; i < 8; i++ {
		h := hebrew.FromAbsolute(abs0 + i)
		dates = append(dates, h)
		wants = append(wants, want{"candle-lighting night " + itoa(i+1), sun(h).Add(-18 * time.Minute), h})
	}
	check(Observance{Name: "Chanukah", Kind: MinorFestival, TimeRule: "chanukah", Dates: dates}, wants)
}

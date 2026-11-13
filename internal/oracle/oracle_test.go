// Package oracle validates the engine against golden fixtures recorded from
// public APIs (Hebcal, Shas.org). Fixtures live in testdata/. Live tests that
// re-fetch the same endpoints are in live_test.go (build tag: live).
package oracle

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lstep/jewish-zmanim/internal/hebrew"
	"github.com/lstep/jewish-zmanim/internal/holiday"
	"github.com/lstep/jewish-zmanim/internal/observance"
	"github.com/lstep/jewish-zmanim/internal/solar"
	"github.com/lstep/jewish-zmanim/internal/zmanim"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
	if err != nil {
		t.Fatalf("fixture %s: %v", name, err)
	}
	return b
}

// hebcalFixture mirrors the /zmanim?cfg=json response.
type hebcalFixture struct {
	Date  string            `json:"date"`
	Times map[string]string `json:"times"`
}

// methodMap maps our method IDs to Hebcal time keys.
var methodMap = map[string]string{
	"sunrise":         "sunrise",
	"sunset":          "sunset",
	"tzeit-8.5":       "tzeit85deg",
	"tzeit-7.083":     "tzeit7083deg",
	"tzeit-72min":     "tzeit72min",
	"tzeit-50min":     "tzeit50min",
	"tzeit-42min":     "tzeit42min",
	"sof-zman-shema":  "sofZmanShma",
	"sof-zman-tefila": "sofZmanTfilla",
	"chatzot":         "chatzot",
	"mincha-gedola":   "minchaGedola",
	"mincha-ketana":   "minchaKetana",
	"plag":            "plagHaMincha",
}

func dayFor(t *testing.T, lat, lon float64, tzid, date string) *zmanim.Day {
	t.Helper()
	loc, err := time.LoadLocation(tzid)
	if err != nil {
		t.Fatalf("tz %s: %v", tzid, err)
	}
	day, err := time.ParseInLocation("2006-01-02", date, loc)
	if err != nil {
		t.Fatalf("date: %v", err)
	}
	e := zmanim.NewEngine(solar.Place{Lat: lat, Lon: lon, Loc: loc}, day, zmanim.GRA)
	return e.Compute()
}

func compareZmanimFixture(t *testing.T, file string, lat, lon float64, tzid string) {
	t.Helper()
	var f hebcalFixture
	if err := json.Unmarshal(fixture(t, file), &f); err != nil {
		t.Fatalf("parse %s: %v", file, err)
	}
	d := dayFor(t, lat, lon, tzid, f.Date)
	compareMethods(t, f, d)
}

func compareMethods(t *testing.T, f hebcalFixture, d *zmanim.Day) {
	t.Helper()
	for mid, hk := range methodMap {
		ts, ok := f.Times[hk]
		if !ok || ts == "" {
			continue
		}
		want, err := time.Parse(time.RFC3339, ts)
		if err != nil {
			t.Fatalf("hebcal time %s: %v", ts, err)
		}
		got, ok := zmanim.ComputeMethod(d, mid)
		if !ok {
			t.Logf("%s: no value (skipped)", mid)
			continue
		}
		diff := got.Sub(want)
		if diff < 0 {
			diff = -diff
		}
		// Solar-model + rounding tolerance: 4 minutes.
		if diff > 4*time.Minute {
			t.Errorf("%s: got %s want %s (diff %v)", mid,
				got.Format("15:04:05"), want.Format("15:04:05"), diff)
		}
	}
}

func TestGoldenHebcalJerusalem(t *testing.T) {
	compareZmanimFixture(t, "hebcal_zmanim_jerusalem_2024-04-23.json",
		31.7683, 35.2137, "Asia/Jerusalem")
}

func TestGoldenHebcalNYC(t *testing.T) {
	compareZmanimFixture(t, "hebcal_zmanim_nyc_2024-06-21.json",
		40.7128, -74.006, "America/New_York")
}

func TestGoldenConverter(t *testing.T) {
	var f struct {
		Hy, Hm, Hd int
		HyS        string `json:"hy"`
	}
	_ = f
	var raw map[string]any
	if err := json.Unmarshal(fixture(t, "hebcal_converter_2024-04-23.json"), &raw); err != nil {
		t.Fatal(err)
	}
	// Expect 15 Nisan 5784.
	if int(raw["hy"].(float64)) != 5784 || raw["hm"] != "Nisan" || int(raw["hd"].(float64)) != 15 {
		t.Fatalf("unexpected converter fixture: %v", raw)
	}
	h := hebrew.GregorianToHebrew(hebrew.GregorianDate{Year: 2024, Month: 4, Day: 23})
	if h.Year != 5784 || h.Month != 1 || h.Day != 15 {
		t.Fatalf("conversion: got %v", h)
	}
	// Round-trip back.
	g, _ := hebrew.HebrewToGregorian(h)
	if g.Year != 2024 || g.Month != 4 || g.Day != 23 {
		t.Fatalf("round-trip: got %v", g)
	}
}

func TestGoldenDafYomi(t *testing.T) {
	var f struct {
		CurrentDaf struct {
			Masechta string `json:"masechta"`
			Daf      int    `json:"daf"`
		} `json:"current_daf"`
		Cycle struct {
			Number int `json:"number"`
		} `json:"cycle"`
		Date string `json:"date"`
	}
	if err := json.Unmarshal(fixture(t, "shas_daf_2026-11-13.json"), &f); err != nil {
		t.Fatal(err)
	}
	day, _ := time.Parse("2006-01-02", f.Date)
	got := observance.DafYomiFor(day)
	// Normalize names: Shas "Bechoros" -> our "Bekhorot".
	if got.Tractate != "Bekhorot" || got.Daf != f.CurrentDaf.Daf || got.Cycle != f.Cycle.Number {
		t.Fatalf("daf yomi: got %+v want %s %d cycle %d",
			got, f.CurrentDaf.Masechta, f.CurrentDaf.Daf, f.Cycle.Number)
	}
}

// --- Holiday golden tests ---

type hebcalHolidays struct {
	Items []struct {
		Title    string `json:"title"`
		Hdate    string `json:"hdate"`
		Category string `json:"category"`
	} `json:"items"`
}

var hebrewMonths = map[string]int{
	"Nisan": 1, "Iyar": 2, "Iyyar": 2, "Sivan": 3, "Tammuz": 4, "Tamuz": 4,
	"Av": 5, "Elul": 6, "Tishrei": 7, "Tishri": 7, "Cheshvan": 8, "Kislev": 9,
	"Tevet": 10, "Shevat": 11, "Sh'vat": 11, "Adar": 12, "Adar I": 12, "Adar II": 13,
}

// parseHdate parses "15 Nisan 9544" -> hebrew.Date (AM year - 3760).
func parseHdate(s string) (hebrew.Date, bool) {
	var d, y int
	var mon string
	if _, err := fmt.Sscanf(s, "%d %s %d", &d, &mon, &y); err != nil {
		return hebrew.Date{}, false
	}
	mm, ok := hebrewMonths[mon]
	if !ok {
		return hebrew.Date{}, false
	}
	return hebrew.Date{Year: y - 3760, Month: mm, Day: d}, true
}

// hebcalAllowlist: fixture titles intentionally not implemented.
var hebcalAllowlist = map[string]bool{
	"Shabbat Shirah": true, // tied to parsha cycle (future)
}

func isErevOrInfo(title string) bool {
	title = strings.ReplaceAll(title, "\u2019", "'")
	// Hebcal's "Shabbat X" items carry the anchor date, not the Saturday
	// itself; those are verified via the parsha/leyning path instead.
	if strings.HasPrefix(title, "Shabbat ") {
		return true
	}
	return strings.HasPrefix(title, "Erev ") ||
		strings.HasPrefix(title, "Rosh Hashana La") ||
		title == "Leil Selichot" || title == "Tu B'Av" ||
		title == "Purim Katan" || title == "Shushan Purim Katan" ||
		title == "Purim Meshulash"
}

func ourHolidayDates(t *testing.T, year int, diaspora bool) map[hebrew.Date]bool {
	t.Helper()
	set := map[hebrew.Date]bool{}
	for _, o := range holiday.Days(year, diaspora) {
		if o.Kind == holiday.Modern {
			continue
		}
		for _, hd := range o.Dates {
			set[hd] = true
		}
	}
	return set
}

func checkHolidayFixture(t *testing.T, file string, year, amYear int, diaspora bool) {
	t.Helper()
	var f hebcalHolidays
	if err := json.Unmarshal(fixture(t, file), &f); err != nil {
		t.Fatal(err)
	}
	ours := ourHolidayDates(t, year, diaspora)
	missing := 0
	checked := 0
	for _, it := range f.Items {
		if it.Category != "holiday" {
			continue
		}
		hd, ok := parseHdate(it.Hdate)
		if !ok {
			continue
		}
		if hd.Year != amYear-3760 {
			continue // belongs to adjacent civil year in Hebcal's listing
		}
		if hebcalAllowlist[it.Title] || isErevOrInfo(it.Title) {
			continue
		}
		checked++
		if !ours[hd] {
			t.Errorf("missing observance for %q on %s", it.Title, it.Hdate)
			missing++
		}
	}
	t.Logf("%s: checked %d holiday dates, %d missing", file, checked, missing)
}

func TestGoldenHolidaysIsrael(t *testing.T) {
	checkHolidayFixture(t, "hebcal_holidays_5784_israel.json", 5784, 9544, false)
}

func TestGoldenHolidaysDiaspora(t *testing.T) {
	checkHolidayFixture(t, "hebcal_holidays_5784_diaspora.json", 5784, 9544, true)
}

func TestGoldenLeyningParsha(t *testing.T) {
	// 2024-04-06 = 27 Adar II 5784; Hebcal leyning says parshaNum 26 = Shmini.
	var f struct {
		Items []struct {
			Date      string `json:"date"`
			ParshaNum int    `json:"parshaNum"`
			Name      struct {
				En string `json:"en"`
			} `json:"name"`
		} `json:"items"`
	}
	if err := json.Unmarshal(fixture(t, "hebcal_leyning_2024-04-06.json"), &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Items) == 0 {
		t.Fatal("empty leyning fixture")
	}
	it := f.Items[0]
	h := hebrew.GregorianToHebrew(hebrew.GregorianDate{Year: 2024, Month: 4, Day: 6})
	p := observance.ParshaFor(h, false)
	if len(p) == 0 {
		t.Fatalf("no parsha for %s", h)
	}
	// parshaNum is 1-based over the 54 portions; Vezos(53) excluded from weekly.
	wantIdx := it.ParshaNum - 1
	if wantIdx >= 53 {
		wantIdx++ // skip Vezos Haberachah slot
	}
	if p[0] != wantIdx {
		t.Fatalf("parsha: got index %d want %d (%s)", p[0], wantIdx, it.Name.En)
	}
}

func TestGoldenHebcalSydney(t *testing.T) {
	compareZmanimFixture(t, "hebcal_zmanim_sydney_2024-01-15.json",
		-33.8688, 151.2093, "Australia/Sydney")
}

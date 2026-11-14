package oracle

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/lstep/jewish-zmanim/internal/hebrew"
	"github.com/lstep/jewish-zmanim/internal/learning"
	"github.com/lstep/jewish-zmanim/internal/observance"
)

// torahCalcLearning mirrors /api/dailylearning?date= response (fields used).
type torahCalcLearning struct {
	Data map[string]json.RawMessage `json:"data"`
}

func (f *torahCalcLearning) name(key string) string {
	var v struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(f.Data[key], &v); err != nil {
		return ""
	}
	return v.Name
}

// normLearning normalizes spelling variants between our table names and
// TorahCalc's display names for comparison.
func normLearning(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, "baba ", "bava ")
	s = strings.ReplaceAll(s, "bechorot", "bekhorot")
	s = strings.TrimPrefix(s, "psalms ")
	s = strings.TrimPrefix(s, "tehillim ")
	return strings.TrimSpace(s)
}

func TestLearningCyclesGolden(t *testing.T) {
	for _, date := range []string{"2024-04-23", "2026-11-14"} {
		var fx torahCalcLearning
		if err := json.Unmarshal(fixture(t, "torahcalc_learning_"+date+".json"), &fx); err != nil {
			t.Fatalf("%s: %v", date, err)
		}
		tm, err := time.Parse("2006-01-02", date)
		if err != nil {
			t.Fatal(err)
		}
		checks := map[string]string{}
		for _, r := range learning.ForDate(tm) {
			checks[r.Cycle] = r.Details
		}
		dy := observance.DafYomiFor(tm)
		checks["daf-yomi"] = dy.Tractate + " " + itoa(dy.Daf)
		dw := observance.DafWeeklyFor(tm)
		checks["daf-weekly"] = dw.Tractate + " " + itoa(dw.Daf)

		want := map[string]string{
			"daf-yomi":     fx.name("dafYomi"),
			"daf-weekly":   fx.name("dafWeekly"),
			"mishna-yomi":  fx.name("mishnaYomi"),
			"perek-yomi":   fx.name("perekYomi"),
			"nach-yomi":    fx.name("nachYomi"),
			"daily-psalms": fx.name("dailyPsalms"),
		}
		for cycle, w := range want {
			got := checks[cycle]
			if normLearning(got) != normLearning(w) {
				t.Errorf("%s %s = %q, want %q", date, cycle, got, w)
			}
		}
	}
}

// torahCalcHachama mirrors /api/hachama response.
type torahCalcHachama struct {
	Data struct {
		HebrewDate struct {
			Year  int `json:"year"`
			Month int `json:"month"`
			Day   int `json:"day"`
		} `json:"hebrewDate"`
		GregorianDate struct {
			Date string `json:"date"`
		} `json:"gregorianDate"`
	} `json:"data"`
}

func TestHachamaGolden(t *testing.T) {
	var fx torahCalcHachama
	if err := json.Unmarshal(fixture(t, "torahcalc_hachama.json"), &fx); err != nil {
		t.Fatal(err)
	}
	h := hebrew.Date{Year: fx.Data.HebrewDate.Year, Month: fx.Data.HebrewDate.Month, Day: fx.Data.HebrewDate.Day}
	got, ok := observance.HachamaForYear(h.Year)
	if !ok || got != h {
		t.Fatalf("HachamaForYear(%d) = %v ok=%v, want %v", h.Year, got, ok, h)
	}
	g, ok := observance.HachamaGregorian(h)
	if !ok || g.Format("2006-01-02") != fx.Data.GregorianDate.Date {
		t.Fatalf("HachamaGregorian = %v ok=%v, want %s", g, ok, fx.Data.GregorianDate.Date)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

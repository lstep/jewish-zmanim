package oracle

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode"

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

// normYerushalmi drops TorahCalc's "Yerushalmi " display prefix, which
// our details strings omit.
func normYerushalmi(s string) string {
	return strings.TrimPrefix(normLearning(s), "yerushalmi ")
}

// normArukh is punctuation-insensitive: the oracle writes "373:4-374:7",
// we write "373.4-374.7".
func normArukh(s string) string {
	var b strings.Builder
	for _, r := range normLearning(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func TestLearningCyclesGolden(t *testing.T) {
	for _, date := range []string{"2024-04-23", "2024-05-11", "2026-11-14"} {
		var fx torahCalcLearning
		if err := json.Unmarshal(fixture(t, "torahcalc_learning_"+date+".json"), &fx); err != nil {
			t.Fatalf("%s: %v", date, err)
		}
		tm, err := time.Parse("2006-01-02", date)
		if err != nil {
			t.Fatal(err)
		}
		checkLearningOracle(t, tm, &fx)
	}
}

// checkLearningOracle compares our daily readings for tm against a
// TorahCalc /api/dailylearning payload — recorded fixture or live fetch.
func checkLearningOracle(t *testing.T, tm time.Time, fx *torahCalcLearning) {
	date := tm.Format("2006-01-02")
	checks := map[string]string{}
	for _, r := range learning.ForDate(tm) {
		checks[r.Cycle] = r.Details
	}

	// Per-cycle normalizers applied to both our output and the oracle
	// name, producing a canonical comparison form.
	norms := map[string]func(string) string{
		"daf-yomi":                 normTractateDaf,
		"daf-weekly":               normTractateDaf,
		"mishna-yomi":              normLearning,
		"perek-yomi":               normLearning,
		"nach-yomi":                normLearning,
		"daily-psalms":             normLearning,
		"rambam-1ch":               normLearning,
		"rambam-3ch":               normRambam3Got,
		"sefer-hamitzvot":          normShmGot,
		"kitzur":                   normKitzurGot,
		"pirkei-avot":              normPirkeiGot,
		"yerushalmi-vilna":         normYerushalmi,
		"yerushalmi-schottenstein": normYerushalmi,
		"shemirat-lashon":          normLearning,
		"chofetz-chaim":            normLearning,
		"arukh-shulchan":           normArukh,
	}
	wantRaw := map[string]string{
		"daf-yomi":                 fx.name("dafYomi"),
		"daf-weekly":               fx.name("dafWeekly"),
		"mishna-yomi":              fx.name("mishnaYomi"),
		"perek-yomi":               fx.name("perekYomi"),
		"nach-yomi":                fx.name("nachYomi"),
		"daily-psalms":             fx.name("dailyPsalms"),
		"rambam-1ch":               fx.name("dailyRambam"),
		"rambam-3ch":               fx.name("dailyRambam3"),
		"sefer-hamitzvot":          fx.name("dailySeferHamitzvos"),
		"kitzur":                   fx.name("kitzurShulchanAruchYomi"),
		"pirkei-avot":              fx.name("pirkeiAvot"),
		"yerushalmi-vilna":         fx.name("yerushalmiYomiVilna"),
		"yerushalmi-schottenstein": fx.name("yerushalmiYomiSchottenstein"),
		"shemirat-lashon":          fx.name("shemiratHaLashon"),
		"chofetz-chaim":            fx.name("chofetzChaim"),
		"arukh-shulchan":           fx.name("arukhHaShulchanYomi"),
	}
	for cycle, w := range wantRaw {
		if w == "" {
			continue // oracle has no reading this day
		}
		n := norms[cycle]
		got := n(checks[cycle])
		ww := n(w)
		if got != ww {
			t.Errorf("%s %s = %q, want %q", date, cycle, checks[cycle], w)
		}
	}
}

// normTractateDaf normalizes "Baba Metzia 55"/"Bechorot 57" to our
// "Bava Metzia 55"/"Bekhorot 57", and strips the " (cycle N)" suffix our
// daf-yomi details carry but the oracle name does not.
func normTractateDaf(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, "baba ", "bava ")
	s = strings.ReplaceAll(s, "bechorot", "bekhorot")
	if i := strings.Index(s, " ("); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

// normRambam3Got is identity for our "Name a | Name b | Name c" form;
// applied to the oracle's "Name a-c" it expands the range.
func normRambam3Got(s string) string {
	if strings.Contains(s, " | ") {
		return strings.ToLower(s)
	}
	return strings.ToLower(normRambam3(s))
}

// normShmGot canonicalizes both encodings. Oracle groups numbers under
// each type ("Positive Commandment 15, 18; Negative Commandment 5");
// ours prefixes each ("P15, P18, N5"). Output: "dayN:p15,p18,n5".
func normShmGot(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	prefix := ""
	if i := strings.Index(s, ":"); i >= 0 {
		prefix = strings.ReplaceAll(s[:i+1], " ", "")
		s = s[i+1:]
	}
	var out []string
	for _, seg := range strings.Split(s, ";") {
		seg = strings.TrimSpace(seg)
		typ := ""
		rest := seg
		switch {
		case strings.HasPrefix(seg, "positive commandment"):
			typ, rest = "p", strings.TrimSpace(strings.TrimPrefix(seg, "positive commandment"))
		case strings.HasPrefix(seg, "negative commandment"):
			typ, rest = "n", strings.TrimSpace(strings.TrimPrefix(seg, "negative commandment"))
		}
		for _, num := range strings.Split(rest, ",") {
			num = strings.TrimSpace(num)
			if num == "" {
				continue
			}
			if typ != "" {
				out = append(out, typ+num)
			} else {
				out = append(out, num)
			}
		}
	}
	return prefix + strings.Join(out, ",")
}

// normKitzurGot reduces both "120:1-E"/"80:36-45" and our
// "120:1-120:E"/"80:36-80:45" to "120:1-E" style.
func normKitzurGot(s string) string {
	s = strings.TrimPrefix(s, "Kitzur Shulchan Aruch ")
	if i := strings.Index(s, "-"); i >= 0 {
		end := s[i+1:]
		if j := strings.Index(end, ":"); j >= 0 {
			end = end[j+1:]
		}
		return strings.ToLower(s[:i] + "-" + end)
	}
	return strings.ToLower(s)
}

// normPirkeiGot strips the "Pirkei Avot " prefix oracle adds.
func normPirkeiGot(s string) string {
	return strings.TrimPrefix(strings.ToLower(s), "pirkei avot ")
}

// normRambam3 expands an oracle "Name a-c" range into our
// "Name a | Name b | Name c" joined form.
func normRambam3(s string) string {
	i := strings.LastIndex(s, " ")
	if i < 0 {
		return s
	}
	name, rng := s[:i], s[i+1:]
	parts := strings.Split(rng, "-")
	if len(parts) != 2 {
		return s
	}
	a, b := 0, 0
	fmt.Sscanf(parts[0], "%d", &a)
	fmt.Sscanf(parts[1], "%d", &b)
	var sb strings.Builder
	for n := a; n <= b; n++ {
		if n > a {
			sb.WriteString(" | ")
		}
		fmt.Fprintf(&sb, "%s %d", name, n)
	}
	return sb.String()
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

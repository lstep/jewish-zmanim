package learning

// Daily-learning cycles ported from hebcal/hebcal-learning lookup tables
// (data verified against TorahCalc /api/dailylearning). All cycles are
// arithmetic on absolute days — no external data needed at runtime.

import (
	"fmt"
	"strings"
	"time"

	"github.com/lstep/jewish-zmanim/internal/hebrew"
)

// absOf converts a civil Gregorian date to the absolute-day count used by
// the Hebrew calendar (day 1 = Monday 1 Tishri year 1).
func absOf(t time.Time) int {
	return hebrew.AbsoluteFromJDN(hebrew.GregorianToJDN(t.Year(), int(t.Month()), t.Day()))
}

func absOfYMD(y, m, d int) int {
	return hebrew.AbsoluteFromJDN(hebrew.GregorianToJDN(y, m, d))
}

// --- Mishnah chapter/mishnah-count table (63 tractates, 525 chapters,
// 4192 mishnayot). Ported from hebcal-learning mishnayot.json. ---

var mishnaChapters = []struct {
	name    string
	perakim []int // mishnah count per chapter (1-based order)
}{
	{"Berakhot", []int{5, 8, 6, 7, 5, 8, 5, 8, 5}},
	{"Peah", []int{6, 8, 8, 11, 8, 11, 8, 9}},
	{"Demai", []int{4, 5, 6, 7, 11, 12, 8}},
	{"Kilayim", []int{9, 11, 7, 9, 8, 9, 8, 6, 10}},
	{"Sheviit", []int{8, 10, 10, 10, 9, 6, 7, 11, 9, 9}},
	{"Terumot", []int{10, 6, 9, 13, 9, 6, 7, 12, 7, 12, 10}},
	{"Maasrot", []int{8, 8, 10, 6, 8}},
	{"Maaser Sheni", []int{7, 10, 13, 12, 15}},
	{"Challah", []int{9, 8, 10, 11}},
	{"Orlah", []int{9, 17, 9}},
	{"Bikkurim", []int{11, 11, 12, 5}},
	{"Shabbat", []int{11, 7, 6, 2, 4, 10, 4, 7, 7, 6, 6, 6, 7, 4, 3, 8, 8, 3, 6, 5, 3, 6, 5, 5}},
	{"Eruvin", []int{10, 6, 9, 11, 9, 10, 11, 11, 4, 15}},
	{"Pesachim", []int{7, 8, 8, 9, 10, 6, 13, 8, 11, 9}},
	{"Shekalim", []int{7, 5, 4, 9, 6, 6, 7, 8}},
	{"Yoma", []int{8, 7, 11, 6, 7, 8, 5, 9}},
	{"Sukkah", []int{11, 9, 15, 10, 8}},
	{"Beitzah", []int{10, 10, 8, 7, 7}},
	{"Rosh Hashanah", []int{9, 9, 8, 9}},
	{"Taanit", []int{7, 10, 9, 8}},
	{"Megillah", []int{11, 6, 6, 10}},
	{"Moed Katan", []int{10, 5, 9}},
	{"Chagigah", []int{8, 7, 8}},
	{"Yevamot", []int{4, 10, 10, 13, 6, 6, 6, 6, 6, 9, 7, 6, 13, 9, 10, 7}},
	{"Ketubot", []int{10, 10, 9, 12, 9, 7, 10, 8, 9, 6, 6, 4, 11}},
	{"Nedarim", []int{4, 5, 11, 8, 6, 10, 9, 7, 10, 8, 12}},
	{"Nazir", []int{7, 10, 7, 7, 7, 11, 4, 2, 5}},
	{"Sotah", []int{9, 6, 8, 5, 5, 4, 8, 7, 15}},
	{"Gittin", []int{6, 7, 8, 9, 9, 7, 9, 10, 10}},
	{"Kiddushin", []int{10, 10, 13, 14}},
	{"Bava Kamma", []int{4, 6, 11, 9, 7, 6, 7, 7, 12, 10}},
	{"Bava Metzia", []int{8, 11, 12, 12, 11, 8, 11, 9, 13, 6}},
	{"Bava Batra", []int{6, 14, 8, 9, 11, 8, 4, 8, 10, 8}},
	{"Sanhedrin", []int{6, 5, 8, 5, 5, 6, 11, 7, 6, 6, 6}},
	{"Makkot", []int{10, 8, 16}},
	{"Shevuot", []int{7, 5, 11, 13, 5, 7, 8, 6}},
	{"Eduyot", []int{14, 10, 12, 12, 7, 3, 9, 7}},
	{"Avodah Zarah", []int{9, 7, 10, 12, 12}},
	{"Avot", []int{18, 16, 18, 22, 23, 11}},
	{"Horayot", []int{5, 7, 8}},
	{"Zevachim", []int{4, 5, 6, 6, 8, 7, 6, 12, 7, 8, 8, 6, 8, 10}},
	{"Menachot", []int{4, 5, 7, 5, 9, 7, 6, 7, 9, 9, 9, 5, 11}},
	{"Chullin", []int{7, 10, 7, 7, 5, 7, 6, 6, 8, 4, 2, 5}},
	{"Bekhorot", []int{7, 9, 4, 10, 6, 12, 7, 10, 8}},
	{"Arakhin", []int{4, 6, 5, 4, 6, 5, 5, 7, 8}},
	{"Temurah", []int{6, 3, 5, 4, 6, 5, 6}},
	{"Keritot", []int{7, 6, 10, 3, 8, 9}},
	{"Meilah", []int{4, 9, 8, 6, 5, 6}},
	{"Tamid", []int{4, 5, 9, 3, 6, 3, 4}},
	{"Middot", []int{9, 6, 8, 7, 4}},
	{"Kinnim", []int{4, 5, 6}},
	{"Kelim", []int{9, 8, 8, 4, 11, 4, 6, 11, 8, 8, 9, 8, 8, 8, 6, 8, 17, 9, 10, 7, 3, 10, 5, 17, 9, 9, 12, 10, 8, 4}},
	{"Oholot", []int{8, 7, 7, 3, 7, 7, 6, 6, 16, 7, 9, 8, 6, 7, 10, 5, 5, 10}},
	{"Negaim", []int{6, 5, 8, 11, 5, 8, 5, 10, 3, 10, 12, 7, 12, 13}},
	{"Parah", []int{4, 5, 11, 4, 9, 5, 12, 11, 9, 6, 9, 11}},
	{"Tahorot", []int{9, 8, 8, 13, 9, 10, 9, 9, 9, 8}},
	{"Mikvaot", []int{8, 10, 4, 5, 6, 11, 7, 5, 7, 8}},
	{"Niddah", []int{7, 7, 7, 7, 9, 14, 5, 4, 11, 8}},
	{"Makhshirin", []int{6, 11, 8, 10, 11, 8}},
	{"Zavim", []int{6, 4, 3, 7, 12}},
	{"Tevul Yom", []int{5, 8, 6, 7}},
	{"Yadayim", []int{5, 4, 5, 8}},
	{"Oktzin", []int{6, 10, 12}},
}

// mishnaRef is one (tractate, perek, mishna) triple.
type mishnaRef struct {
	tractate string
	perek    int
	mishna   int
}

var (
	perekList  []mishnaRef // one entry per chapter (525)
	mishnaList []mishnaRef // one entry per mishna (4192)
)

func init() {
	for _, tr := range mishnaChapters {
		for pi, count := range tr.perakim {
			perekList = append(perekList, mishnaRef{tr.name, pi + 1, 0})
			for mi := 1; mi <= count; mi++ {
				mishnaList = append(mishnaList, mishnaRef{tr.name, pi + 1, mi})
			}
		}
	}
}

// --- Cycle epochs (Gregorian) ---

var (
	mishnaYomiEpoch = absOfYMD(1947, 5, 20) // 1 Sivan 5707
	perekYomiEpoch  = absOfYMD(2002, 2, 9)  // 27 Sh'vat 5762
	nachYomiEpoch   = absOfYMD(2007, 11, 1) // 20 Cheshvan 5768
	dafWeeklyEpoch  = absOfYMD(2005, 3, 6)  // 25 Adar I 5765
)

const (
	mishnaYomiLen = 2096 // 4192 mishnayot / 2 per day
	perekYomiLen  = 525
	nachYomiLen   = 742
	dafWeeklyLen  = 2711 * 7 // one week per daf slot
)

// --- Nach Yomi table (books after the Torah; 742 chapters) ---

var nachBooks = []struct {
	name     string
	chapters int
}{
	{"Joshua", 24}, {"Judges", 21}, {"I Samuel", 31}, {"II Samuel", 24},
	{"I Kings", 22}, {"II Kings", 25}, {"Isaiah", 66}, {"Jeremiah", 52},
	{"Ezekiel", 48}, {"Hosea", 14}, {"Joel", 4}, {"Amos", 9},
	{"Obadiah", 1}, {"Jonah", 4}, {"Micah", 7}, {"Nachum", 3},
	{"Habakkuk", 3}, {"Zephaniah", 3}, {"Haggai", 2}, {"Zechariah", 14},
	{"Malachi", 3}, {"Psalms", 150}, {"Proverbs", 31}, {"Job", 42},
	{"Song of Songs", 8}, {"Ruth", 4}, {"Lamentations", 5},
	{"Ecclesiastes", 12}, {"Esther", 10}, {"Daniel", 12}, {"Ezra", 10},
	{"Nehemiah", 13}, {"I Chronicles", 29}, {"II Chronicles", 36},
}

var nachList []struct {
	book    string
	chapter int
}

func init() {
	for _, b := range nachBooks {
		for c := 1; c <= b.chapters; c++ {
			nachList = append(nachList, struct {
				book    string
				chapter int
			}{b.name, c})
		}
	}
}

// --- Public API ---

// Reading is one daily-learning result.
type Reading struct {
	Cycle   string `json:"cycle"`
	Name    string `json:"name"`
	Details string `json:"details"`
}

func dayNum(abs, epoch, length int) int {
	d := (abs - epoch) % length
	if d < 0 {
		d += length
	}
	return d
}

// MishnaYomi returns the two mishnayot for a Gregorian date.
func MishnaYomi(t time.Time) (string, bool) {
	abs := absOf(t)
	if abs < mishnaYomiEpoch {
		return "", false
	}
	d := dayNum(abs, mishnaYomiEpoch, mishnaYomiLen)
	a, b := mishnaList[2*d], mishnaList[2*d+1]
	return formatMishnaPair(a, b), true
}

func formatMishnaPair(a, b mishnaRef) string {
	if a.tractate == b.tractate && a.perek == b.perek {
		if a.mishna+1 == b.mishna {
			return fmt.Sprintf("%s %d:%d-%d", a.tractate, a.perek, a.mishna, b.mishna)
		}
	}
	return fmt.Sprintf("%s %d:%d / %s %d:%d", a.tractate, a.perek, a.mishna, b.tractate, b.perek, b.mishna)
}

// PerekYomi returns the Mishna chapter for a Gregorian date.
func PerekYomi(t time.Time) (string, bool) {
	abs := absOf(t)
	if abs < perekYomiEpoch {
		return "", false
	}
	r := perekList[dayNum(abs, perekYomiEpoch, perekYomiLen)]
	return fmt.Sprintf("%s %d", r.tractate, r.perek), true
}

// NachYomi returns the Nach chapter for a Gregorian date.
func NachYomi(t time.Time) (string, bool) {
	abs := absOf(t)
	if abs < nachYomiEpoch {
		return "", false
	}
	r := nachList[dayNum(abs, nachYomiEpoch, nachYomiLen)]
	return fmt.Sprintf("%s %d", r.book, r.chapter), true
}

// psalmSchedule is the 30-day Tehillim cycle indexed by Hebrew day of
// month; index 0 is unused. Psalm 119 spans two days via verse ranges.
// Ported from hebcal-learning psalmsBase.ts.
var psalmSchedule = [31][2]string{
	{}, {"1", "9"}, {"10", "17"}, {"18", "22"}, {"23", "28"}, {"29", "34"},
	{"35", "38"}, {"39", "43"}, {"44", "48"}, {"49", "54"}, {"55", "59"},
	{"60", "65"}, {"66", "68"}, {"69", "71"}, {"72", "76"}, {"77", "78"},
	{"79", "82"}, {"83", "87"}, {"88", "89"}, {"90", "96"}, {"97", "103"},
	{"104", "105"}, {"106", "107"}, {"108", "112"}, {"113", "118"},
	{"119:1", "119:96"}, {"119:97", "119:176"}, {"120", "134"},
	{"135", "139"}, {"140", "144"}, {"145", "150"},
}

// hebrewDaysInMonth returns 29 or 30 for the given Hebrew month.
func hebrewDaysInMonth(y, m int) int {
	if _, ok := hebrew.ToAbsolute(hebrew.Date{Year: y, Month: m, Day: 30}); ok {
		return 30
	}
	return 29
}

// DailyPsalms returns the Tehillim portion for a Hebrew date, e.g. "23-28"
// or "119:1-119:96". On the 29th of a 29-day month it returns "140-150"
// (the combined 29th+30th portion).
func DailyPsalms(h hebrew.Date) string {
	if h.Day == 29 && hebrewDaysInMonth(h.Year, h.Month) == 29 {
		return "140-150"
	}
	p := psalmSchedule[h.Day]
	return p[0] + "-" + p[1]
}

// CycleIDs lists the daily-learning cycle identifiers for --cycle filtering.
func CycleIDs() []string {
	return []string{
		"mishna-yomi", "perek-yomi", "nach-yomi", "daily-psalms",
		"daf-yomi", "daf-weekly", "rambam-1ch", "rambam-3ch",
		"sefer-hamitzvot", "929", "kitzur", "tanya", "pirkei-avot",
		"dirshu-amud", "yerushalmi-vilna", "yerushalmi-schottenstein",
		"shemirat-lashon", "chofetz-chaim", "arukh-shulchan", "dirshu-halacha",
		"tanakh-yomi",
	}
}

// ForDate returns all daily-learning readings for a Gregorian date.
// Cycles that have not yet begun or have no reading today are omitted.
func ForDate(t time.Time) []Reading {
	return ForDateIL(t, false)
}

// ForDateIL is ForDate with the Israel schedule flag (affects Pirkei
// Avot holiday skips).
func ForDateIL(t time.Time, il bool) []Reading {
	var out []Reading
	if s, ok := MishnaYomi(t); ok {
		out = append(out, Reading{Cycle: "mishna-yomi", Name: "Mishna Yomi", Details: s})
	}
	if s, ok := PerekYomi(t); ok {
		out = append(out, Reading{Cycle: "perek-yomi", Name: "Perek Yomi", Details: s})
	}
	if s, ok := NachYomi(t); ok {
		out = append(out, Reading{Cycle: "nach-yomi", Name: "Nach Yomi", Details: s})
	}
	h := hebrew.GregorianToHebrew(hebrew.GregorianDate{Year: t.Year(), Month: int(t.Month()), Day: t.Day()})
	out = append(out, Reading{Cycle: "daily-psalms", Name: "Daily Psalms", Details: DailyPsalms(h)})
	if s, ok := DailyRambam1(t); ok {
		out = append(out, Reading{Cycle: "rambam-1ch", Name: "Daily Rambam (1 ch.)", Details: s})
	}
	if s, ok := DailyRambam3(t); ok {
		out = append(out, Reading{Cycle: "rambam-3ch", Name: "Daily Rambam (3 ch.)", Details: s})
	}
	if s, ok := SeferHaMitzvot(t); ok {
		out = append(out, Reading{Cycle: "sefer-hamitzvot", Name: "Sefer HaMitzvot", Details: s})
	}
	if n, ok := Nine29For(t); ok {
		out = append(out, Reading{Cycle: "929", Name: "929 Tanakh", Details: fmt.Sprintf("%s %d (cycle %d, ch. %d)", n.Book, n.BookChap, n.Cycle, n.Chapter)})
	}
	if s, ok := KitzurShulchanAruch(h, 'A'); ok {
		out = append(out, Reading{Cycle: "kitzur", Name: "Kitzur Shulchan Aruch", Details: s})
	}
	if s, ok := TanyaYomi(h); ok {
		out = append(out, Reading{Cycle: "tanya", Name: "Tanya Yomi", Details: s})
	}
	if chs, ok := PirkeiAvot(h, il); ok {
		parts := make([]string, len(chs))
		for i, c := range chs {
			parts[i] = fmt.Sprint(c)
		}
		out = append(out, Reading{Cycle: "pirkei-avot", Name: "Pirkei Avot", Details: strings.Join(parts, "-")})
	}
	if a, ok := DirshuAmudFor(t); ok {
		out = append(out, Reading{Cycle: "dirshu-amud", Name: "Dirshu Amud Yomi", Details: fmt.Sprintf("%s %d%s", a.Tractate, a.Amud, a.Side)})
	}
	if y, ok := YerushalmiVilnaFor(t); ok {
		out = append(out, Reading{Cycle: "yerushalmi-vilna", Name: "Yerushalmi Yomi (Vilna)", Details: fmt.Sprintf("%s %d", y.Tractate, y.Blatt)})
	}
	if y, ok := YerushalmiSchottensteinFor(t); ok {
		out = append(out, Reading{Cycle: "yerushalmi-schottenstein", Name: "Yerushalmi Yomi (Schottenstein)", Details: fmt.Sprintf("%s %d", y.Tractate, y.Blatt)})
	}
	if s, ok := ShemiratHaLashonFor(h); ok {
		book := fmt.Sprintf("Book %d", s.Book)
		if s.Book == 1 {
			book = "Book I"
		}
		details := book
		if s.Section != "x" {
			details += ", " + s.Section
		}
		out = append(out, Reading{Cycle: "shemirat-lashon", Name: "Shemirat HaLashon", Details: fmt.Sprintf("%s %s", details, rangeStr(s.Begin, s.End))})
	}
	if c, ok := ChofetzChaimFor(h); ok {
		out = append(out, Reading{Cycle: "chofetz-chaim", Name: "Chofetz Chaim", Details: fmt.Sprintf("%s %s", c.Section, rangeStr(c.Begin, c.End))})
	}
	if a, ok := ArukhHaShulchanFor(t); ok {
		out = append(out, Reading{Cycle: "arukh-shulchan", Name: "Arukh HaShulchan Yomi", Details: a})
	}
	if d, ok := DirshuHalachaFor(t); ok {
		details := fmt.Sprintf("Shulchan Aruch OC %s", rangeStr(d.Begin, d.End))
		if d.Review {
			details += " (review)"
		} else if d.Daf > 0 {
			details += fmt.Sprintf(" (Mishnah Berurah %d%s)", d.Daf, d.Side)
		}
		out = append(out, Reading{Cycle: "dirshu-halacha", Name: "Dirshu Daf HaYomi B'Halacha", Details: details})
	}
	if y, ok := TanakhYomiFor(t); ok {
		verses := y.Verses
		if verses != "" && verses[0] >= '0' && verses[0] <= '9' {
			verses = y.Book + " " + verses
		}
		out = append(out, Reading{Cycle: "tanakh-yomi", Name: "Tanakh Yomi", Details: fmt.Sprintf("%s Seder %s (%s)", y.Book, y.Seder, verses)})
	}
	return out
}

// rangeStr formats a begin-end pair, collapsing equal or empty ends.
func rangeStr(b, e string) string {
	if e == "" || e == b {
		return b
	}
	return b + "-" + e
}

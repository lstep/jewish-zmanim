// Package observance implements recurring Jewish observances: weekly
// Torah portions (Parashat HaShavua), Daf Yomi, Omer, Birkat HaChama,
// Shmita/Jubilee indicators, and daily-learning cycles.
package observance

import (
	"sort"

	"github.com/lstep/jewish-zmanim/internal/hebrew"
)

// Parsha names (English, American Ashkenazic transliteration) and Hebrew,
// indexed 0..53 in Torah order.
var parshaNames = [54]string{
	"Bereishis", "Noach", "Lech Lecha", "Vayeira", "Chayei Sarah", "Toldos",
	"Vayeitzei", "Vayishlach", "Vayeishev", "Mikeitz", "Vayigash", "Vayechi",
	"Shemos", "Va'eira", "Bo", "Beshalach", "Yisro", "Mishpatim", "Terumah",
	"Tetzaveh", "Ki Sisa", "Vayakhel", "Pekudei", "Vayikra", "Tzav", "Shemini",
	"Tazria", "Metzora", "Acharei Mos", "Kedoshim", "Emor", "Behar",
	"Bechukosai", "Bamidbar", "Nasso", "Beha'aloscha", "Shelach", "Korach",
	"Chukas", "Balak", "Pinchas", "Mattos", "Masei", "Devarim", "Va'eschanan",
	"Eikev", "Re'eh", "Shoftim", "Ki Seitzei", "Ki Savo", "Nitzavim",
	"Vayeilech", "Haazinu", "Vezos Haberachah",
}

var parshaNamesHebrew = [54]string{
	"בראשית", "נח", "לך לך", "וירא", "חיי שרה", "תולדות", "ויצא", "וישלח",
	"וישב", "מקץ", "ויגש", "ויחי", "שמות", "וארא", "בא", "בשלח", "יתרו",
	"משפטים", "תרומה", "תצוה", "כי תשא", "ויקהל", "פקודי", "ויקרא", "צו",
	"שמיני", "תזריע", "מצורע", "אחרי מות", "קדושים", "אמור", "בהר", "בחוקותי",
	"במדבר", "נשא", "בהעלותך", "שלח", "קרח", "חקת", "בלק", "פינחס", "מטות",
	"מסעי", "דברים", "ואתחנן", "עקב", "ראה", "שופטים", "כי תצא", "כי תבא",
	"נצבים", "וילך", "האזינו", "וזאת הברכה",
}

// Parsha indices used by the doubling rules.
const (
	pVayakhel   = 21
	pTazria     = 26
	pAchareiMos = 28
	pBehar      = 31
	pChukas     = 38
	pMattos     = 41
	pNitzavim   = 50
)

// abs converts Hebrew y/m/d to absolute day.
func abs(y, m, d int) int {
	a, ok := hebrew.ToAbsolute(hebrew.Date{Year: y, Month: m, Day: d})
	if !ok {
		return -1
	}
	return a
}

// pyWeekday converts to Monday=0..Sunday=6 (pyluach/Python convention).
func pyWeekday(absDay int) int {
	w := hebrew.Weekday(absDay) // 0=Sun..6=Sat
	return (w + 6) % 7
}

// nextShabbat returns the absolute day of the Shabbat on or after absDay.
func nextShabbat(absDay int) int {
	for hebrew.Weekday(absDay) != 6 {
		absDay++
	}
	return absDay
}

// floorDiv is mathematical floor division (Python // semantics).
func floorDiv(a, b int) int {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}

// parshaless reports whether the Shabbat on absDay has no weekly parsha
// (Yom Tov). Ported from pyluach._parshaless.
func parshaless(absDay int, israel bool) bool {
	h := hebrew.FromAbsolute(absDay)
	m, day := h.Month, h.Day
	// Israel reads a parsha on days that are Yom Tov in the diaspora.
	if israel && ((m == 7 && day == 23) || (m == 1 && day == 22) || (m == 3 && day == 7)) {
		return false
	}
	if m == 7 {
		if day == 1 || day == 2 || day == 10 {
			return true
		}
		if day >= 15 && day <= 23 {
			return true
		}
	}
	if m == 1 && day >= 15 && day <= 22 {
		return true
	}
	if m == 3 && (day == 6 || day == 7) {
		return true
	}
	return false
}

// parshaTable builds the map Shabbat(abs day) -> parsha indices for the
// Hebrew year containing the given Shabbat cycle (year = Hebrew year of RH).
// Ported from pyluach._gentable (Bromberg algorithm).
func parshaTable(year int, israel bool) map[int][]int {
	// deque: [51,52] + [0..51]
	queue := make([]int, 0, 54)
	queue = append(queue, 51, 52)
	for i := 0; i < 52; i++ {
		queue = append(queue, i)
	}
	table := map[int][]int{}

	leap := hebrew.IsLeap(year)
	pesachAbs := abs(year, 1, 15)
	pesachday := pyWeekday(pesachAbs)
	rhAbs := abs(year, 7, 1)
	shabbos := nextShabbat(rhAbs)
	if pyWeekday(rhAbs) > 4 {
		queue = queue[1:]
	}

	for {
		h := hebrew.FromAbsolute(shabbos)
		if h.Year != year {
			break
		}
		if parshaless(shabbos, israel) {
			table[shabbos] = nil
		} else {
			p := queue[0]
			queue = queue[1:]
			table[shabbos] = []int{p}
			if (p == pVayakhel && floorDiv(abs(year, 1, 14)-shabbos, 7) < 3) ||
				((p == pTazria || p == pAchareiMos) && !leap) ||
				(p == pBehar && !leap && (!israel || pesachday != 7)) ||
				(p == pChukas && !israel && pesachday == 5) ||
				(p == pMattos && floorDiv(abs(year, 5, 9)-shabbos, 7) < 2) ||
				(p == pNitzavim && pyWeekday(abs(year+1, 7, 1)) > 4) {
				p2 := queue[0]
				queue = queue[1:]
				table[shabbos] = append(table[shabbos], p2)
			}
		}
		shabbos += 7
	}
	return table
}

// ParshaFor returns the weekly parsha for the Shabbat on or after the
// given Hebrew date. Returns nil slice if that Shabbat is Yom Tov.
// israel selects the Israel (1-day Yom Tov) schedule.
func ParshaFor(h hebrew.Date, israel bool) []int {
	absDay, ok := hebrew.ToAbsolute(h)
	if !ok {
		return nil
	}
	sb := nextShabbat(absDay)
	y := hebrew.FromAbsolute(sb).Year
	return parshaTable(y, israel)[sb]
}

// ParshaNames returns display names for parsha indices.
func ParshaNames(idxs []int, hebrewOut bool) []string {
	if idxs == nil {
		return nil
	}
	out := make([]string, len(idxs))
	for i, n := range idxs {
		if hebrewOut {
			out[i] = parshaNamesHebrew[n]
		} else {
			out[i] = parshaNames[n]
		}
	}
	return out
}

// WeeklySchedule returns all Shabbat readings for the Hebrew year,
// sorted by date. Entries with empty Parsha are Yom Tov Shabbatot.
type ShabbatReading struct {
	Date   hebrew.Date
	Abs    int
	Parsha []int // nil = Yom Tov
}

func WeeklySchedule(year int, israel bool) []ShabbatReading {
	t := parshaTable(year, israel)
	keys := make([]int, 0, len(t))
	for k := range t {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	out := make([]ShabbatReading, len(keys))
	for i, k := range keys {
		out[i] = ShabbatReading{Date: hebrew.FromAbsolute(k), Abs: k, Parsha: t[k]}
	}
	return out
}

// SpecialParsha returns the special Torah reading ("four parshios") for
// the Shabbat on or after the given Hebrew date: "", "Shekalim",
// "Zachor", "Parah" or "Hachodesh". Ported from pyluach.
func SpecialParsha(h hebrew.Date) string {
	sb := nextShabbat(mustAbs(h))
	y := h.Year
	adar := 12
	if hebrew.IsLeap(y) {
		adar = 13
	}
	rcAdar := abs(y, adar, 1)
	if sb <= rcAdar && rcAdar-sb < 7 {
		return "Shekalim"
	}
	sbH := hebrew.FromAbsolute(sb)
	if sbH.Month == adar {
		purim := abs(y, adar, 14)
		if sb < purim && purim-sb < 7 {
			return "Zachor"
		}
		// Parah: the Adar Shabbat immediately before the Hachodesh Shabbat.
		if hachodeshOn(sb + 7) {
			return "Parah"
		}
	}
	if hachodeshOn(sb) {
		return "Hachodesh"
	}
	return ""
}

func mustAbs(h hebrew.Date) int {
	a, _ := hebrew.ToAbsolute(h)
	return a
}

func hachodeshOn(shabbatAbs int) bool {
	h := hebrew.FromAbsolute(shabbatAbs)
	rcNissan := abs(h.Year, 1, 1)
	return shabbatAbs <= rcNissan && rcNissan-shabbatAbs < 7
}

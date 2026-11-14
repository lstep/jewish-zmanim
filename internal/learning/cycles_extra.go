package learning

// Additional daily-learning cycles ported from hebcal/hebcal-learning
// (BSD-2-Clause). Schedule data lives in data/*.json, embedded at build
// time; all arithmetic uses the absolute-day count.

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/lstep/jewish-zmanim/internal/hebrew"
)

//go:embed data/mishnehTorah.json
var mishnehTorahJSON []byte

//go:embed data/seferHaMitzvot.json
var seferHaMitzvotJSON []byte

//go:embed data/kitzurSa.json
var kitzurSaJSON []byte

//go:embed data/tanyaYomi.json
var tanyaYomiJSON []byte

//go:embed data/tanakhNumChap.json
var tanakhNumChapJSON []byte

type rambamSection struct {
	Name string `json:"name"`
	Ch   int    `json:"ch"`
}

var (
	mishnehTorah   []rambamSection
	seferHaMitzvot []string
	kitzurSa       map[string][]string
	tanyaTables    struct {
		Regular map[string][]string `json:"regular"`
		Leap    map[string][]string `json:"leap"`
	}
	tanakhBooks []struct {
		Name     string `json:"name"`
		Chapters int    `json:"chapters"`
	}
)

// decodeOrderedObject decodes a JSON object into ordered key/value pairs.
func decodeOrderedObject(data []byte, fn func(key string, raw json.RawMessage) error) error {
	dec := json.NewDecoder(strings.NewReader(string(data)))
	if _, err := dec.Token(); err != nil { // {
		return err
	}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		key := tok.(string)
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return err
		}
		if err := fn(key, raw); err != nil {
			return err
		}
	}
	_, err := dec.Token() // }
	return err
}

func init() {
	if err := decodeOrderedObject(mishnehTorahJSON, func(k string, raw json.RawMessage) error {
		var ch int
		if err := json.Unmarshal(raw, &ch); err != nil {
			return err
		}
		mishnehTorah = append(mishnehTorah, rambamSection{Name: k, Ch: ch})
		return nil
	}); err != nil {
		panic("mishnehTorah.json: " + err.Error())
	}
	if err := json.Unmarshal(seferHaMitzvotJSON, &seferHaMitzvot); err != nil {
		panic("seferHaMitzvot.json: " + err.Error())
	}
	if err := json.Unmarshal(kitzurSaJSON, &kitzurSa); err != nil {
		panic("kitzurSa.json: " + err.Error())
	}
	if err := json.Unmarshal(tanyaYomiJSON, &tanyaTables); err != nil {
		panic("tanyaYomi.json: " + err.Error())
	}
	if err := decodeOrderedObject(tanakhNumChapJSON, func(k string, raw json.RawMessage) error {
		var ch int
		if err := json.Unmarshal(raw, &ch); err != nil {
			return err
		}
		tanakhBooks = append(tanakhBooks, struct {
			Name     string `json:"name"`
			Chapters int    `json:"chapters"`
		}{Name: k, Chapters: ch})
		return nil
	}); err != nil {
		panic("tanakhNumChap.json: " + err.Error())
	}
	if err := decodeOrderedObject(amudimJSON, func(k string, raw json.RawMessage) error {
		var n int
		if err := json.Unmarshal(raw, &n); err != nil {
			return err
		}
		dirshuAmudShas = append(dirshuAmudShas, struct {
			Name   string `json:"name"`
			Amudim int    `json:"amudim"`
		}{Name: k, Amudim: n})
		dirshuAmudTotal += n
		return nil
	}); err != nil {
		panic("amudim.json: " + err.Error())
	}
}

// tableMonthName maps our Nisan-first month numbers to the English month
// names used as keys in the embedded JSON tables.
func tableMonthName(y, m int) string {
	switch m {
	case 1:
		return "Nisan"
	case 2:
		return "Iyyar"
	case 3:
		return "Sivan"
	case 4:
		return "Tamuz"
	case 5:
		return "Av"
	case 6:
		return "Elul"
	case 7:
		return "Tishrei"
	case 8:
		return "Cheshvan"
	case 9:
		return "Kislev"
	case 10:
		return "Tevet"
	case 11:
		return "Sh'vat"
	case 12:
		if hebrew.IsLeap(y) {
			return "Adar I"
		}
		return "Adar"
	case 13:
		return "Adar II"
	}
	return ""
}

// --- Daily Rambam (Mishneh Torah) ---

var (
	rambamEpoch  = absOfYMD(1984, 4, 29) // 27 Nisan 5744
	rambamCycle1 = 1017
	rambamCycle3 = rambamCycle1 / 3 // 339
)

var rambamFirst4Verses = [4][3]string{
	{"1-21", "22-33", "34-45"},           // Transmission of the Oral Law
	{"1-83", "84-166", "167-248"},        // Positive Mitzvot
	{"1-122", "123-245", "246-365"},      // Negative Mitzvot
	{"1:1-4:8", "5:1-9:9", "10:1-14:10"}, // Overview of Mishneh Torah Contents
}

type rambamReading struct {
	Name  string
	Perek string
}

func rambamChap(idx int, secs []rambamSection) rambamReading {
	total := idx
	for j, s := range secs {
		if total < s.Ch {
			chapNum := total + 1
			perek := fmt.Sprint(chapNum)
			if j < 4 {
				perek = rambamFirst4Verses[j][chapNum-1]
			}
			return rambamReading{Name: s.Name, Perek: perek}
		}
		total -= s.Ch
	}
	return rambamReading{}
}

// DailyRambam1 returns the one-chapter-a-day Mishneh Torah reading.
func DailyRambam1(t time.Time) (string, bool) {
	abs := absOf(t)
	if abs < rambamEpoch {
		return "", false
	}
	r := rambamChap((abs-rambamEpoch)%rambamCycle1, mishnehTorah)
	if r.Name == "The Order of Prayer" && r.Perek == "4" {
		r.Perek = "4-5"
	}
	return r.Name + " " + r.Perek, true
}

// DailyRambam3 returns the three-chapters-a-day reading (three sections
// joined by " | "). Two schedule adjustments vs the 1-chapter cycle:
// Order of Prayer has 5 days; Leavened and Unleavened Bread combines its
// final two chapters.
func DailyRambam3(t time.Time) (string, bool) {
	abs := absOf(t)
	if abs < rambamEpoch {
		return "", false
	}
	secs := make([]rambamSection, len(mishnehTorah))
	copy(secs, mishnehTorah)
	secs[15].Ch = 5 // The Order of Prayer
	secs[20].Ch = 8 // Leavened and Unleavened Bread
	idx := ((abs - rambamEpoch) % rambamCycle3) * 3
	r1 := rambamChap(idx, secs)
	if r1.Name == "Leavened and Unleavened Bread" && r1.Perek == "8" {
		r1.Perek = "8-9"
	}
	parts := []string{
		r1.Name + " " + r1.Perek,
		rambamChap(idx+1, secs).Name + " " + rambamChap(idx+1, secs).Perek,
		rambamChap(idx+2, secs).Name + " " + rambamChap(idx+2, secs).Perek,
	}
	return strings.Join(parts, " | "), true
}

// --- Sefer HaMitzvot ---

// SeferHaMitzvot returns the daily mitzvah reading (339-day cycle from
// 29 April 1984, same epoch as Daily Rambam).
func SeferHaMitzvot(t time.Time) (string, bool) {
	abs := absOf(t)
	if abs < rambamEpoch {
		return "", false
	}
	d := (abs - rambamEpoch) % len(seferHaMitzvot)
	return fmt.Sprintf("Day %d: %s", d+1, seferHaMitzvot[d]), true
}

// --- 929 (Tanakh B'yachad) ---

var (
	nine29Epoch     = absOfYMD(2014, 12, 21) // cycle 1 start (Sunday)
	nine29Cycle2    = absOfYMD(2018, 7, 15)  // cycle 2 start
	nine29EndCycle1 = absOfYMD(2018, 4, 18)  // historical cycle-1 end
)

const (
	nine29CycleDays      = 1302 // LAST_CHAPTER_OFFSET 1298 + 4
	nine29LastChapterOff = 1298
	nine29TotalChapters  = 929
)

// Nine29 is one day's 929 reading.
type Nine29 struct {
	Cycle    int
	Chapter  int // 1..929 within cycle
	Book     string
	BookChap int
}

// ceilDiv returns ceil(a/b) for b>0, matching JavaScript Math.ceil
// semantics for negative dividends (Go truncates toward zero).
func ceilDiv(a, b int) int {
	if a < 0 {
		return a / b
	}
	return (a + b - 1) / b
}

// chaptersInDays counts chapters read in the first `days` days of a cycle
// (5 chapters/week, Fri/Sat skipped).
func chaptersInDays(days int) int {
	return days/7*5 + min(days%7, 5)
}

func nine29Book(chapter int) (book string, bookChap int) {
	remaining := chapter
	for _, b := range tanakhBooks {
		if remaining <= b.Chapters {
			return b.Name, remaining
		}
		remaining -= b.Chapters
	}
	return "", 0
}

// Nine29For returns the 929 reading for a Gregorian date, or ok=false on
// skip days (Fri/Sat) and wind-down days between cycles.
func Nine29For(t time.Time) (Nine29, bool) {
	abs := absOf(t)
	if abs < nine29Epoch {
		return Nine29{}, false
	}
	var cycle int
	var cycleStart int
	if abs < nine29Cycle2 {
		cycle, cycleStart = 1, nine29Epoch
	} else {
		elapsed := (abs - nine29Cycle2) / nine29CycleDays
		cycle, cycleStart = 2+elapsed, nine29Cycle2+elapsed*nine29CycleDays
	}
	w := hebrew.Weekday(abs) // 0=Sun..6=Sat
	if w == 5 || w == 6 {    // Friday or Saturday
		return Nine29{}, false
	}
	end := cycleStart + nine29LastChapterOff
	if cycle == 1 {
		end = nine29EndCycle1
	}
	if abs > end {
		return Nine29{}, false
	}
	chap := chaptersInDays(abs-cycleStart) + 1
	book, bookChap := nine29Book(chap)
	return Nine29{Cycle: cycle, Chapter: chap, Book: book, BookChap: bookChap}, true
}

// --- Kitzur Shulchan Aruch Yomi ---

// KitzurShulchanAruch returns the day's reading "begin-end" for a Hebrew
// date. leapOption 'A' (default) or 'B' selects the Adar II track.
// ok=false for 30 Cheshvan and 30 Adar I (no entry in the table).
func KitzurShulchanAruch(h hebrew.Date, leapOption byte) (string, bool) {
	if h.Day == 30 && (h.Month == 8 || h.Month == 12) { // 30 Cheshvan / 30 Adar I
		return "", false
	}
	name := tableMonthName(h.Year, h.Month)
	if hebrew.IsLeap(h.Year) && h.Month == 13 {
		name = "Leap Option " + string(leapOption)
	}
	arr := kitzurSa[name]
	if h.Day-1 >= len(arr) || arr[h.Day-1] == "" {
		return "", false
	}
	return arr[h.Day-1], true
}

// --- Tanya Yomi ---

var tanyaBooks = map[string]string{
	"LA": "Likkutei Amarim",
	"SY": "Shaar HaYichud VehaEmunah",
	"IT": "Iggeret HaTeshuvah",
	"IK": "Iggeret HaKodesh",
	"KA": "Kuntres Acharon",
}

var tanyaCycleStartKislev = 19

// tanyaCycleYear returns the Hebrew year in which the Tanya Yomi cycle
// containing h began (cycles start 19 Kislev).
func tanyaCycleYear(h hebrew.Date) int {
	if h.Month == 7 || h.Month == 8 || (h.Month == 9 && h.Day < tanyaCycleStartKislev) {
		return h.Year - 1
	}
	return h.Year
}

// TanyaYomi returns the Tanya portion for a Hebrew date, formatted as
// "Book[ section] chap:verse" (chapter omitted for verse-only refs).
func TanyaYomi(h hebrew.Date) (string, bool) {
	table := tanyaTables.Regular
	if hebrew.IsLeap(tanyaCycleYear(h)) {
		table = tanyaTables.Leap
	}
	arr := table[tableMonthName(h.Year, h.Month)]
	if h.Day-1 >= len(arr) || arr[h.Day-1] == "" {
		return "", false
	}
	return formatTanyaRef(arr[h.Day-1]), true
}

// formatTanyaRef converts "LA 33:6" / "LA, Compiler's Foreword 9" style
// refs to readable form.
func formatTanyaRef(ref string) string {
	parts := strings.SplitN(ref, " ", 2)
	if len(parts) != 2 {
		return ref
	}
	book := tanyaBooks[parts[0]]
	if book == "" {
		book = parts[0]
	}
	return book + " " + parts[1]
}

// --- Pirkei Avot ---

// PirkeiAvot returns the chapter(s) studied on a Shabbat between Pesach
// and Rosh Hashanah, or ok=false when there is no reading (non-Shabbat,
// holiday skip, or outside the window). il selects the Israel schedule.
func PirkeiAvot(h hebrew.Date, il bool) ([]int, bool) {
	hAbs, ok := hebrew.ToAbsolute(h)
	if !ok {
		return nil, false
	}
	if hebrew.Weekday(hAbs) != 6 { // not Shabbat
		return nil, false
	}
	pesach7Abs, ok := hebrew.ToAbsolute(hebrew.Date{Year: h.Year, Month: 1, Day: 21})
	if !ok || hAbs <= pesach7Abs {
		return nil, false
	}
	first := pesach7Abs + 6 // day after Pesach (22 Nisan)
	weekDiff := ceilDiv(hAbs-first, 7)
	// Holidays on which Pirkei Avot is skipped or not counted.
	var skipped []int
	if !il {
		skipped = append(skipped,
			pesach7Abs+1, // 8th day Pesach (diaspora only)
		)
		siv7, _ := hebrew.ToAbsolute(hebrew.Date{Year: h.Year, Month: 3, Day: 7}) // 2nd Shavuot
		skipped = append(skipped, siv7)
	}
	av8, _ := hebrew.ToAbsolute(hebrew.Date{Year: h.Year, Month: 5, Day: 8})
	skipped = append(skipped, av8, av8+1) // erev Tisha B'Av + Tisha B'Av
	for _, hd := range skipped {
		if hd == hAbs {
			return nil, false
		}
		if hd <= hAbs && hebrew.Weekday(hd) == 6 {
			weekDiff--
		}
	}
	if weekDiff < 0 {
		return nil, false
	}
	if weekDiff < 18 {
		return []int{weekDiff%6 + 1}, true
	}
	rhAbs, ok := hebrew.ToAbsolute(hebrew.Date{Year: h.Year + 1, Month: 7, Day: 1})
	if !ok {
		return nil, false
	}
	last := rhAbs - 6
	weeksRemain := ceilDiv(last-hAbs, 7)
	switch weeksRemain {
	case 0:
		return []int{5, 6}, true
	case 1:
		return []int{3, 4}, true
	case 2:
		if weekDiff%6 == 1 {
			return []int{2}, true
		}
		return []int{1, 2}, true
	case 3:
		return []int{1}, true
	}
	return nil, false
}

// --- Dirshu Amud HaYomi ---

//go:embed data/amudim.json
var amudimJSON []byte

var dirshuAmudShas []struct {
	Name   string `json:"name"`
	Amudim int    `json:"amudim"`
}

var dirshuAmudTotal int

var dirshuAmudEpoch = absOfYMD(2023, 10, 16) // 1 Cheshvan 5784

// DirshuAmudYomi is one amud (half-page) of the Babylonian Talmud.
type DirshuAmudYomi struct {
	Tractate string
	Amud     int    // daf number (starts at 2)
	Side     string // "a" or "b"
}

// DirshuAmudFor returns the amud studied on a Gregorian date.
func DirshuAmudFor(t time.Time) (DirshuAmudYomi, bool) {
	abs := absOf(t)
	if abs < dirshuAmudEpoch {
		return DirshuAmudYomi{}, false
	}
	dno := (abs - dirshuAmudEpoch) % dirshuAmudTotal
	total := 0
	for _, tr := range dirshuAmudShas {
		if dno < total+tr.Amudim {
			idx := dno - total
			amud := 2 + idx/2
			side := "a"
			if idx%2 == 1 {
				side = "b"
			}
			return DirshuAmudYomi{Tractate: tr.Name, Amud: amud, Side: side}, true
		}
		total += tr.Amudim
	}
	return DirshuAmudYomi{}, false
}

package learning

// Dirshu Daf HaYomi B'Halacha (daily Mishnah Berurah), ported from
// hebcal/hebcal-learning dirshuDafHalachaBase.ts (BSD-2-Clause).
// Not a perpetual cycle: readings are a transcribed finite table ending
// 31 August 2027; later dates return ok=false.

import (
	_ "embed"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

//go:embed data/dirshuDafHalacha.json
var dirshuHalachaJSON []byte

var dirshuHalacha struct {
	Amud struct {
		From    int            `json:"from"`
		Volumes []int          `json:"volumes"`
		Extra   map[string]int `json:"extra"`
	} `json:"amud"`
	Readings []string `json:"readings"`
}

var (
	dirshuHalachaEpoch = absOfYMD(2022, 2, 20) // 19 Adar I 5782, siman 1
	dirshuHalachaWeek0 int
	dirshuHalachaExtra []struct {
		at    int
		count int
	}
)

func init() {
	if err := json.Unmarshal(dirshuHalachaJSON, &dirshuHalacha); err != nil {
		panic("dirshuDafHalacha.json: " + err.Error())
	}
	dirshuHalachaWeek0 = dirshuHalachaEpoch - dirshuHalachaEpoch%7 // Sunday on/before epoch
	for k, v := range dirshuHalacha.Amud.Extra {
		if idx, err := strconv.Atoi(k); err == nil {
			dirshuHalachaExtra = append(dirshuHalachaExtra, struct {
				at    int
				count int
			}{idx, v})
		}
	}
}

// DirshuHalachaReading is one day of the schedule.
type DirshuHalachaReading struct {
	Begin  string // e.g. "345:1" or "361"
	End    string // empty when Begin covers the whole day
	Review bool   // Friday/Shabbat chazarah of the week
	Daf    int    // 0 when unknown (review days, pre-2024-06-11)
	Side   string // "a"/"b", empty with Daf
}

// halachaOrdinal counts learning days (Sun-Thu) from week0.
func halachaOrdinal(abs int) int {
	n := abs - dirshuHalachaWeek0
	week := n / 7
	return week*5 + (n - week*7)
}

// halachaAmud returns the daf/side for reading index idx.
func halachaAmud(idx int) (int, string) {
	if idx < dirshuHalacha.Amud.From {
		return 0, ""
	}
	volStart := dirshuHalacha.Amud.Volumes[0]
	for _, v := range dirshuHalacha.Amud.Volumes {
		if v > idx {
			break
		}
		volStart = v
	}
	n := idx - volStart
	for _, e := range dirshuHalachaExtra {
		if e.at >= volStart && e.at < idx {
			n += e.count
		}
	}
	side := "a"
	if n%2 == 1 {
		side = "b"
	}
	return 2 + n/2, side
}

// DirshuHalachaFor returns the reading for a Gregorian date, or
// ok=false beyond the transcribed schedule (after 2027-08-31).
func DirshuHalachaFor(t time.Time) (DirshuHalachaReading, bool) {
	abs := absOf(t)
	if abs < dirshuHalachaEpoch {
		return DirshuHalachaReading{}, false
	}
	dow := abs % 7 // 0=Sunday
	if dow < 5 {
		idx := halachaOrdinal(abs) // startOrdinal is 0 (epoch is a Sunday)
		if idx >= len(dirshuHalacha.Readings) {
			return DirshuHalachaReading{}, false
		}
		b, e := splitHalacha(dirshuHalacha.Readings[idx])
		daf, side := halachaAmud(idx)
		return DirshuHalachaReading{Begin: b, End: e, Daf: daf, Side: side}, true
	}
	// Friday/Shabbat: review the Sun-Thu just completed.
	first := halachaOrdinal(abs - dow)
	last := first + 4
	if first < 0 || last >= len(dirshuHalacha.Readings) {
		return DirshuHalachaReading{}, false
	}
	b, _ := splitHalacha(dirshuHalacha.Readings[first])
	lb, le := splitHalacha(dirshuHalacha.Readings[last])
	end := le
	if end == "" {
		end = lb
	}
	if end == b {
		end = ""
	}
	return DirshuHalachaReading{Begin: b, End: end, Review: true}, true
}

func splitHalacha(s string) (string, string) {
	if i := strings.Index(s, "-"); i >= 0 {
		return s[:i], s[i+1:]
	}
	return s, ""
}

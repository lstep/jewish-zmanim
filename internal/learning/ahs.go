package learning

// Arukh HaShulchan Yomi, ported from hebcal/hebcal-learning
// arukhHaShulchanYomiBase.ts (BSD-2-Clause). 1,719-day cycle from
// 29 May 2020 (6 Sivan 5780).

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"time"
)

//go:embed data/arukhHaShulchanYomi.json
var ahsJSON []byte

var ahsTable [][2]json.RawMessage

var ahsSections = []string{"", "Orach Chaim", "Yoreh De'ah", "Even HaEzer", "Choshen Mishpat"}

var ahsEpoch = absOfYMD(2020, 5, 29)

func init() {
	if err := json.Unmarshal(ahsJSON, &ahsTable); err != nil {
		panic("arukhHaShulchanYomi.json: " + err.Error())
	}
}

// ArukhHaShulchanFor returns the day's section and verse range.
func ArukhHaShulchanFor(t time.Time) (string, bool) {
	abs := absOf(t)
	if abs < ahsEpoch {
		return "", false
	}
	d := (abs - ahsEpoch) % len(ahsTable)
	var sec int
	var verse string
	if err := json.Unmarshal(ahsTable[d][0], &sec); err != nil {
		return "", false
	}
	if err := json.Unmarshal(ahsTable[d][1], &verse); err != nil {
		return "", false
	}
	return fmt.Sprintf("%s %s", ahsSections[sec], verse), true
}

//go:build live

package oracle

// Live oracle tests — re-fetch the same endpoints recorded in testdata/
// and re-run the comparisons. Opt-in: go test -tags=live ./internal/oracle/
// or ZMANIM_LIVE=1 (CI runs this weekly).

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/lstep/jewish-zmanim/internal/observance"
)

func fetch(t *testing.T, url string) []byte {
	t.Helper()
	var resp *http.Response
	var err error
	for i := 0; i < 4; i++ {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			t.Fatalf("request %s: %v", url, err)
		}
		req.Header.Set("User-Agent", "zmanim-oracle-test/0.1 (+https://github.com/lstep/jewish-zmanim)")
		resp, err = http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("GET %s: %v", url, err)
		}
		if resp.StatusCode == 429 {
			wait := 5 * time.Second
			if ra := resp.Header.Get("Retry-After"); ra != "" {
				if d, err := time.ParseDuration(ra + "s"); err == nil {
					wait = d
				}
			}
			resp.Body.Close()
			time.Sleep(wait)
			continue
		}
		break
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		t.Fatalf("GET %s: %d %s", url, resp.StatusCode, b)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read %s: %v", url, err)
	}
	return b
}

func TestLiveHebcalJerusalem(t *testing.T) {
	b := fetch(t, "https://www.hebcal.com/zmanim?cfg=json&latitude=31.7683&longitude=35.2137&tzid=Asia/Jerusalem&date=2024-04-23&sec=1")
	var f hebcalFixture
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	d := dayFor(t, 31.7683, 35.2137, "Asia/Jerusalem", f.Date)
	compareMethods(t, f, d)
}

func TestLiveHebcalNYC(t *testing.T) {
	b := fetch(t, "https://www.hebcal.com/zmanim?cfg=json&latitude=40.7128&longitude=-74.006&tzid=America/New_York&date=2024-06-21&sec=1")
	var f hebcalFixture
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	d := dayFor(t, 40.7128, -74.006, "America/New_York", f.Date)
	compareMethods(t, f, d)
}

// TestLiveTorahCalcLearning re-fetches /api/dailylearning for the same
// dates as the recorded fixtures and re-runs the golden comparison.
func TestLiveTorahCalcLearning(t *testing.T) {
	for _, date := range []string{"2024-04-23", "2024-05-11", "2026-11-14"} {
		b := fetch(t, "https://www.torahcalc.com/api/dailylearning?date="+date)
		var fx torahCalcLearning
		if err := json.Unmarshal(b, &fx); err != nil {
			t.Fatalf("%s: %v", date, err)
		}
		tm, err := time.Parse("2006-01-02", date)
		if err != nil {
			t.Fatal(err)
		}
		checkLearningOracle(t, tm, &fx)
	}
}

func TestLiveShasDafYomi(t *testing.T) {
	b := fetch(t, "https://www.shas.org/daf-yomi-api/?date=2026-11-13")
	var f struct {
		CurrentDaf struct {
			Masechta string `json:"masechta"`
			Daf      int    `json:"daf"`
		} `json:"current_daf"`
		Cycle struct {
			Number int `json:"number"`
		} `json:"cycle"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	day, _ := time.Parse("2006-01-02", "2026-11-13")
	got := observance.DafYomiFor(day)
	if got.Tractate != "Bekhorot" || got.Daf != f.CurrentDaf.Daf || got.Cycle != f.Cycle.Number {
		t.Fatalf("daf yomi: got %+v want %s %d cycle %d",
			got, f.CurrentDaf.Masechta, f.CurrentDaf.Daf, f.Cycle.Number)
	}
}

package learning

import (
	"testing"
	"time"
)

func TestDirshuHalachaEpoch(t *testing.T) {
	tm, _ := time.Parse("2006-01-02", "2022-02-20")
	r, ok := DirshuHalachaFor(tm)
	if !ok || r.Begin != "1:1" || r.Review {
		t.Errorf("epoch = %+v ok=%v", r, ok)
	}
	// Friday 2022-02-25 reviews Sun-Thu: b=1:1 e=lastE of Thu
	tm2, _ := time.Parse("2006-01-02", "2022-02-25")
	r2, ok2 := DirshuHalachaFor(tm2)
	t.Logf("fri: %+v ok=%v", r2, ok2)
	// after end
	tm3, _ := time.Parse("2006-01-02", "2027-09-01")
	if _, ok3 := DirshuHalachaFor(tm3); ok3 {
		t.Error("post-end should be false")
	}
}

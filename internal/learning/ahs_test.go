package learning

import (
	"testing"
	"time"
)

func TestAHS(t *testing.T) {
	for _, d := range []string{"2020-05-29", "2026-11-14"} {
		tm, _ := time.Parse("2006-01-02", d)
		s, ok := ArukhHaShulchanFor(tm)
		t.Log(d, s, ok)
	}
}

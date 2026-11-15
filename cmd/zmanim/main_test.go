package main

import (
	"flag"
	"reflect"
	"testing"
)

func testFlagSet() *flag.FlagSet {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.Bool("json", false, "")
	fs.Bool("israel", false, "")
	fs.String("cycle", "", "")
	fs.Int("limit", 20, "")
	return fs
}

func TestSplitArgsFlagsAfterPositional(t *testing.T) {
	fs := testFlagSet()
	flags, pos := splitArgs([]string{"paris", "--json", "fr", "--limit", "5", "--cycle=x"}, fs)
	wantFlags := []string{"--json", "--limit", "5", "--cycle=x"}
	wantPos := []string{"paris", "fr"}
	if !reflect.DeepEqual(flags, wantFlags) || !reflect.DeepEqual(pos, wantPos) {
		t.Fatalf("flags=%v pos=%v", flags, pos)
	}
}

func TestSplitArgsBoolDoesNotEatPositional(t *testing.T) {
	fs := testFlagSet()
	flags, pos := splitArgs([]string{"--json", "paris"}, fs)
	if !reflect.DeepEqual(flags, []string{"--json"}) || !reflect.DeepEqual(pos, []string{"paris"}) {
		t.Fatalf("flags=%v pos=%v", flags, pos)
	}
}

func TestSplitArgsDashDash(t *testing.T) {
	fs := testFlagSet()
	flags, pos := splitArgs([]string{"--json", "--", "--notaflag", "pos"}, fs)
	if !reflect.DeepEqual(flags, []string{"--json"}) {
		t.Fatalf("flags=%v", flags)
	}
	if !reflect.DeepEqual(pos, []string{"--notaflag", "pos"}) {
		t.Fatalf("pos=%v", pos)
	}
}

func TestSplitArgsLoneDashIsPositional(t *testing.T) {
	fs := testFlagSet()
	_, pos := splitArgs([]string{"-", "x"}, fs)
	if !reflect.DeepEqual(pos, []string{"-", "x"}) {
		t.Fatalf("pos=%v", pos)
	}
}

func TestSplitArgsUnknownFlagTreatedAsValued(t *testing.T) {
	// A flag not registered on fs is assumed to take a value (conservative:
	// it may consume the next arg). Registered bool flags never do.
	fs := testFlagSet()
	_, pos := splitArgs([]string{"--bogus", "pos"}, fs)
	if len(pos) != 0 {
		t.Fatalf("pos=%v", pos)
	}
}

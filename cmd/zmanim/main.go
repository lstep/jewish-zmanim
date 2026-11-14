// Command zmanim calculates Hebrew dates, solar times (zmanim), holidays
// and observances. Dependency-free; embeds the IANA tz database.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/lstep/jewish-zmanim/internal/geo"
	"github.com/lstep/jewish-zmanim/internal/hebrew"
	"github.com/lstep/jewish-zmanim/internal/holiday"
	"github.com/lstep/jewish-zmanim/internal/learning"
	"github.com/lstep/jewish-zmanim/internal/observance"
	"github.com/lstep/jewish-zmanim/internal/solar"
	"github.com/lstep/jewish-zmanim/internal/zmanim"
)

var version = "dev"

type commonFlags struct {
	lat, lon, elev float64
	tz, city       string
	jsonOut        bool
	fs             *flag.FlagSet
}

func parseCommon(fs *flag.FlagSet) *commonFlags {
	c := &commonFlags{fs: fs}
	fs.Float64Var(&c.lat, "lat", 31.778, "latitude")
	fs.Float64Var(&c.lon, "lon", 35.235, "longitude (east positive)")
	fs.Float64Var(&c.elev, "elev", 0, "elevation meters")
	fs.StringVar(&c.tz, "tz", "Asia/Jerusalem", "IANA timezone")
	fs.StringVar(&c.city, "city", "", "city name, e.g. 'Paris' or 'New York, US' (overrides lat/lon/tz unless they are also given)")
	fs.BoolVar(&c.jsonOut, "json", false, "JSON output")
	return c
}

// explicitlySet reports whether flag name was provided on the command line.
func (c *commonFlags) explicitlySet(name string) bool {
	set := false
	c.fs.Visit(func(f *flag.Flag) {
		if f.Name == name {
			set = true
		}
	})
	return set
}

// place resolves --city/--lat/--lon/--tz into a solar.Place. It also
// returns a human-readable city description ("" when --city is unset).
func (c *commonFlags) place() (solar.Place, string, error) {
	lat, lon, tz := c.lat, c.lon, c.tz
	desc := ""
	if c.city != "" {
		city, notice, err := geo.Lookup(c.city)
		if err != nil {
			return solar.Place{}, "", err
		}
		if notice != "" {
			fmt.Fprintln(os.Stderr, "note:", notice)
		}
		lat, lon, tz = city.Lat, city.Lon, city.TZ
		desc = city.Name
		if city.CC != "" {
			desc += ", " + city.CC
		}
		// Explicit --lat/--lon/--tz still win over the city defaults.
		if c.explicitlySet("lat") {
			lat = c.lat
		}
		if c.explicitlySet("lon") {
			lon = c.lon
		}
		if c.explicitlySet("tz") {
			tz = c.tz
		}
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return solar.Place{}, "", fmt.Errorf("timezone %q: %w", tz, err)
	}
	return solar.Place{Lat: lat, Lon: lon, Elev: c.elev, Loc: loc}, desc, nil
}

// splitArgs separates flag args from positional args so flags may appear
// after positional arguments (Go's flag package stops at the first
// positional). boolFlags lists flag names that take no value.
func splitArgs(args []string, boolFlags map[string]bool) (flags, pos []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
			name := strings.TrimLeft(a, "-")
			if j := strings.IndexByte(name, '='); j >= 0 {
				name = name[:j]
			}
			if !boolFlags[name] && !strings.Contains(a, "=") && i+1 < len(args) {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		pos = append(pos, a)
	}
	return
}

var hebrewMonthNums = map[string]int{
	"nissan": 1, "nisan": 1, "iyar": 2, "iyyar": 2, "sivan": 3, "tammuz": 4,
	"av": 5, "elul": 6, "tishri": 7, "tishrei": 7, "cheshvan": 8, "chesvan": 8,
	"kislev": 9, "tevet": 10, "shevat": 11, "shvat": 11, "adar": 12, "adar i": 12,
	"adar ii": 13, "adari": 12, "adarii": 13,
}

// parseHebrewDate parses "15 Nisan 5784" / "15-Adar-II-5784" -> hebrew.Date.
func parseHebrewDate(s string) (hebrew.Date, error) {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ' ' || r == '-' || r == ','
	})
	if len(fields) < 3 {
		return hebrew.Date{}, fmt.Errorf("bad Hebrew date %q (want '15 Nisan 5784')", s)
	}
	var d hebrew.Date
	if _, err := fmt.Sscanf(fields[0], "%d", &d.Day); err != nil {
		return d, fmt.Errorf("bad day in %q", s)
	}
	mon := strings.ToLower(strings.Join(fields[1:len(fields)-1], " "))
	m, ok := hebrewMonthNums[mon]
	if !ok {
		return d, fmt.Errorf("unknown Hebrew month %q", mon)
	}
	d.Month = m
	if _, err := fmt.Sscanf(fields[len(fields)-1], "%d", &d.Year); err != nil {
		return d, fmt.Errorf("bad year in %q", s)
	}
	return d, nil
}

func parseDate(s string, loc *time.Location) (time.Time, error) {
	if s == "" {
		return time.Now().In(loc), nil
	}
	for _, layout := range []string{"2006-01-02", "2006-01-02T15:04", time.RFC3339} {
		if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("bad date %q (want YYYY-MM-DD)", s)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "convert":
		err = cmdConvert(os.Args[2:])
	case "date":
		err = cmdDate(os.Args[2:])
	case "molad":
		err = cmdMolad(os.Args[2:])
	case "holidays":
		err = cmdHolidays(os.Args[2:])
	case "parsha":
		err = cmdParsha(os.Args[2:])
	case "daf":
		err = cmdDaf(os.Args[2:])
	case "omer":
		err = cmdOmer(os.Args[2:])
	case "yahrzeit":
		err = cmdYahrzeit(os.Args[2:])
	case "learning":
		err = cmdLearning(os.Args[2:])
	case "hachama":
		err = cmdHachama(os.Args[2:])
	case "cities":
		err = cmdCities(os.Args[2:])
	case "zmanim":
		err = cmdZmanim(os.Args[2:])
	case "methods":
		err = cmdMethods(os.Args[2:])
	case "explain":
		err = cmdExplain(os.Args[2:])
	case "docs":
		err = cmdDocs(os.Args[2:])
	case "version", "--version", "-v":
		fmt.Println(version)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `zmanim - Jewish calendar and zmanim calculator

Usage: zmanim <command> [flags]

Commands:
  convert    Convert between Gregorian and Hebrew dates
  date       Show Hebrew date (+ weekday) for a Gregorian date
  molad      Show molad (conjunction) times for a Hebrew year
  holidays   List festivals/fasts for a Hebrew year (--times for halachic times)
  parsha     Weekly Torah portion for a date (--israel, --year for full schedule)
  daf        Daf Yomi for a date
  omer       Omer count for a date
  yahrzeit   Yahrzeit dates for a Hebrew date
  learning   Daily-learning cycles (Mishna/Perek/Nach Yomi, Psalms, Daf-a-Week)
  hachama    Birkat HaChama date for a Hebrew year (--next for upcoming)
  cities     Search the built-in city database (name, country, coords, tz)
  zmanim     Compute zmanim for a location/date
  methods    List all zmanim methods
  explain    Show documentation for a method
  docs       Regenerate docs/ from the method registry
  version    Print version

Common flags: --lat --lon --elev --tz --city --json
`)
}

func cmdConvert(args []string) error {
	fs := flag.NewFlagSet("convert", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() { fmt.Fprintln(os.Stderr, "usage: zmanim convert <--g2h 2024-04-09 | --h2g 15 1 5784>") }
	g2h := fs.Bool("g2h", false, "Gregorian -> Hebrew")
	h2g := fs.Bool("h2g", false, "Hebrew -> Gregorian (args: day month year)")
	julian := fs.Bool("julian", false, "use Julian calendar")
	if err := fs.Parse(args); err != nil {
		return err
	}
	switch {
	case *g2h:
		if fs.NArg() != 1 {
			return fmt.Errorf("convert --g2h needs YYYY-MM-DD")
		}
		t, err := time.Parse("2006-01-02", fs.Arg(0))
		if err != nil {
			return err
		}
		g := hebrew.GregorianDate{Year: t.Year(), Month: int(t.Month()), Day: t.Day()}
		var h hebrew.Date
		if *julian {
			h = hebrew.JulianToHebrew(g)
		} else {
			h = hebrew.GregorianToHebrew(g)
		}
		fmt.Println(h.String())
	case *h2g:
		if fs.NArg() != 3 {
			return fmt.Errorf("convert --h2g needs day month year")
		}
		var d, m, y int
		fmt.Sscanf(fs.Arg(0), "%d", &d)
		fmt.Sscanf(fs.Arg(1), "%d", &m)
		fmt.Sscanf(fs.Arg(2), "%d", &y)
		h := hebrew.Date{Year: y, Month: m, Day: d}
		var g hebrew.GregorianDate
		var ok bool
		if *julian {
			g, ok = hebrew.HebrewToJulian(h)
		} else {
			g, ok = hebrew.HebrewToGregorian(h)
		}
		if !ok {
			return fmt.Errorf("invalid Hebrew date %v", h)
		}
		fmt.Printf("%04d-%02d-%02d\n", g.Year, g.Month, g.Day)
	default:
		// Friendly form: "zmanim convert 15 Nisan 5784".
		if fs.NArg() > 0 {
			h, err := parseHebrewDate(strings.Join(fs.Args(), " "))
			if err != nil {
				return err
			}
			g, ok := hebrew.HebrewToGregorian(h)
			if !ok {
				return fmt.Errorf("invalid Hebrew date %v", h)
			}
			fmt.Printf("%04d-%02d-%02d\n", g.Year, g.Month, g.Day)
			return nil
		}
		return fmt.Errorf("specify --g2g/--g2h or a Hebrew date like '15 Nisan 5784'")
	}
	return nil
}

func firstOrEmpty(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

func cmdDate(args []string) error {
	fs := flag.NewFlagSet("date", flag.ContinueOnError)
	cf := parseCommon(fs)
	fs.Usage = func() { fmt.Fprintln(os.Stderr, "usage: zmanim date [YYYY-MM-DD] [--tz ...] [--json]") }
	fa, pa := splitArgs(args, map[string]bool{"json": true})
	if err := fs.Parse(fa); err != nil {
		return err
	}
	p, _, err := cf.place()
	if err != nil {
		return err
	}
	t, err := parseDate(firstOrEmpty(pa), p.Loc)
	if err != nil {
		return err
	}
	g := hebrew.GregorianDate{Year: t.Year(), Month: int(t.Month()), Day: t.Day()}
	h := hebrew.GregorianToHebrew(g)
	out := map[string]any{
		"gregorian":   t.Format("2006-01-02"),
		"weekday":     t.Weekday().String(),
		"hebrew":      h.String(),
		"hebrew_year": h.Year, "hebrew_month": hebrew.MonthName(h.Month), "hebrew_day": h.Day,
		"leap": hebrew.IsLeap(h.Year),
	}
	if cf.jsonOut {
		return json.NewEncoder(os.Stdout).Encode(out)
	}
	fmt.Printf("%s %s\nHebrew: %s (year %d, %s)\n", out["gregorian"], out["weekday"], h, h.Year, hebrew.MonthName(h.Month))
	return nil
}

func cmdMolad(args []string) error {
	fs := flag.NewFlagSet("molad", flag.ContinueOnError)
	fs.Usage = func() { fmt.Fprintln(os.Stderr, "usage: zmanim molad <hebrew-year> [--json]") }
	jsonOut := fs.Bool("json", false, "")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("molad needs a Hebrew year")
	}
	var y int
	fmt.Sscanf(fs.Arg(0), "%d", &y)
	// Print molad of each month + RH.
	type row struct {
		Month  string `json:"month"`
		AbsDay int    `json:"abs_day"`
		Time   string `json:"time"`
	}
	rows := []row{}
	names := []struct {
		m    int
		name string
	}{
		{7, "Tishri"}, {8, "Cheshvan"}, {9, "Kislev"}, {10, "Tevet"},
		{11, "Shvat"}, {12, "Adar"}, {13, "Adar II"}, {1, "Nisan"}, {2, "Iyar"},
		{3, "Sivan"}, {4, "Tammuz"}, {5, "Av"}, {6, "Elul"},
	}
	for _, nm := range names {
		abs, ch, ok := hebrew.Molad(y, nm.m)
		if !ok {
			continue
		}
		hh, mm, ss := hebrew.MoladTime(ch)
		rows = append(rows, row{nm.name, abs, fmt.Sprintf("%02d:%02d:%02d", hh, mm, ss)})
	}
	if *jsonOut {
		return json.NewEncoder(os.Stdout).Encode(rows)
	}
	rh := hebrew.RoshHashanah(y)
	fmt.Printf("Moladot for Hebrew year %d (Rosh Hashanah abs day %d):\n", y, rh)
	for _, r := range rows {
		fmt.Printf("  %-10s abs day %6d  %s\n", r.Month, r.AbsDay, r.Time)
	}
	return nil
}

func cmdHolidays(args []string) error {
	fs := flag.NewFlagSet("holidays", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	cf := parseCommon(fs)
	diaspora := fs.Bool("diaspora", false, "diaspora (2-day Yom Tov) rules")
	times := fs.Bool("times", false, "compute halachic times (needs --lat --lon --tz)")
	opinion := fs.String("opinion", "gra", "opinion for times")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: zmanim holidays <hebrew-year|YYYY-MM-DD> [--diaspora] [--times] [--json]")
	}
	fa, pa := splitArgs(args, map[string]bool{"diaspora": true, "times": true, "json": true})
	if err := fs.Parse(fa); err != nil {
		return err
	}
	if len(pa) != 1 {
		return fmt.Errorf("holidays needs a Hebrew year or Gregorian date")
	}
	// Determine Hebrew year.
	var hy int
	if t, err := time.Parse("2006-01-02", pa[0]); err == nil {
		hy = hebrew.GregorianToHebrew(hebrew.GregorianDate{Year: t.Year(), Month: int(t.Month()), Day: t.Day()}).Year
	} else {
		fmt.Sscanf(pa[0], "%d", &hy)
	}
	if hy < 1 {
		return fmt.Errorf("bad year/date %q", pa[0])
	}
	obs := holiday.Days(hy, *diaspora)
	// Sort by first date.
	sort.Slice(obs, func(i, j int) bool {
		ai, _ := hebrew.ToAbsolute(obs[i].Dates[0])
		aj, _ := hebrew.ToAbsolute(obs[j].Dates[0])
		return ai < aj
	})

	// Optional halachic times.
	var p solar.Place
	var op zmanim.Opinion
	var dayFn func(h hebrew.Date) *zmanim.Day
	if *times {
		var err error
		p, _, err = cf.place()
		if err != nil {
			return err
		}
		op, _ = zmanim.OpinionByID(*opinion)
		dayFn = func(h hebrew.Date) *zmanim.Day {
			g, ok := hebrew.HebrewToGregorian(h)
			if !ok {
				return &zmanim.Day{}
			}
			ct := time.Date(g.Year, time.Month(g.Month), g.Day, 12, 0, 0, 0, p.Loc)
			return zmanim.NewEngine(p, ct, op).Compute()
		}
	}

	type row struct {
		Date   string   `json:"date"`
		Name   string   `json:"name"`
		Hebrew string   `json:"hebrew"`
		Kind   string   `json:"kind"`
		Times  []string `json:"times,omitempty"`
	}
	kindName := map[holiday.Kind]string{
		holiday.YomTov: "yom-tov", holiday.Fast: "fast",
		holiday.MinorFestival: "minor", holiday.RoshChodesh: "rosh-chodesh",
		holiday.SpecialShabbat: "special-shabbat", holiday.Modern: "modern",
	}
	rows := []row{}
	for _, o := range obs {
		if *times && dayFn != nil {
			// Group timed events by Hebrew date.
			byDate := map[string][]string{}
			var order []string
			for _, ev := range holiday.Times(o, p, op, dayFn) {
				k := ev.Date.String()
				if _, seen := byDate[k]; !seen {
					order = append(order, k)
				}
				byDate[k] = append(byDate[k], ev.Name+"="+ev.At.Format("15:04"))
			}
			for _, k := range order {
				rows = append(rows, row{Date: k, Name: o.Name, Hebrew: o.Hebrew,
					Kind: kindName[o.Kind], Times: byDate[k]})
			}
			continue
		}
		for _, hd := range o.Dates {
			rows = append(rows, row{Date: hd.String(), Name: o.Name, Hebrew: o.Hebrew, Kind: kindName[o.Kind]})
		}
	}
	if cf.jsonOut {
		return json.NewEncoder(os.Stdout).Encode(rows)
	}
	for _, r := range rows {
		line := fmt.Sprintf("%-14s %-28s %-14s %s", r.Date, r.Name, r.Kind, "")
		if len(r.Times) > 0 {
			line += " | " + strings.Join(r.Times, ", ")
		}
		fmt.Println(line)
	}
	return nil
}

func cmdParsha(args []string) error {
	fs := flag.NewFlagSet("parsha", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	cf := parseCommon(fs)
	israel := fs.Bool("israel", false, "Israel schedule (1-day Yom Tov)")
	year := fs.Int("year", 0, "Hebrew year: print full weekly schedule")
	hebrewOut := fs.Bool("hebrew", false, "Hebrew portion names")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: zmanim parsha [YYYY-MM-DD] [--israel] [--year N] [--hebrew] [--json]")
	}
	fa, pa := splitArgs(args, map[string]bool{"israel": true, "hebrew": true, "json": true})
	if err := fs.Parse(fa); err != nil {
		return err
	}
	if *year != 0 {
		sched := observance.WeeklySchedule(*year, *israel)
		if cf.jsonOut {
			type row struct {
				Date   string   `json:"date"`
				Parsha []string `json:"parsha"`
			}
			rows := []row{}
			for _, s := range sched {
				rows = append(rows, row{s.Date.String(), observance.ParshaNames(s.Parsha, *hebrewOut)})
			}
			return json.NewEncoder(os.Stdout).Encode(rows)
		}
		for _, s := range sched {
			names := observance.ParshaNames(s.Parsha, *hebrewOut)
			lbl := "(Yom Tov)"
			if len(names) > 0 {
				lbl = strings.Join(names, ", ")
			}
			fmt.Printf("%-18s %s\n", s.Date, lbl)
		}
		return nil
	}
	if len(pa) != 1 {
		return fmt.Errorf("parsha needs a date (or --year)")
	}
	t, err := time.Parse("2006-01-02", pa[0])
	if err != nil {
		return err
	}
	h := hebrew.GregorianToHebrew(hebrew.GregorianDate{Year: t.Year(), Month: int(t.Month()), Day: t.Day()})
	p := observance.ParshaFor(h, *israel)
	names := observance.ParshaNames(p, *hebrewOut)
	if cf.jsonOut {
		return json.NewEncoder(os.Stdout).Encode(map[string]any{
			"date": pa[0], "hebrew": h.String(), "parsha": names,
			"special": observance.SpecialParsha(h),
		})
	}
	if len(names) == 0 {
		fmt.Println("No weekly parsha (Yom Tov or special reading)")
	} else {
		fmt.Println(strings.Join(names, ", "))
	}
	if sp := observance.SpecialParsha(h); sp != "" {
		fmt.Println("Special: " + sp)
	}
	return nil
}

func cmdDaf(args []string) error {
	fs := flag.NewFlagSet("daf", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	cf := parseCommon(fs)
	fs.Usage = func() { fmt.Fprintln(os.Stderr, "usage: zmanim daf [YYYY-MM-DD] [--json]") }
	fa, pa := splitArgs(args, map[string]bool{"json": true})
	if err := fs.Parse(fa); err != nil {
		return err
	}
	var t time.Time
	var err error
	if len(pa) == 0 {
		t = time.Now()
	} else {
		t, err = time.Parse("2006-01-02", pa[0])
		if err != nil {
			return err
		}
	}
	d := observance.DafYomiFor(t)
	if cf.jsonOut {
		return json.NewEncoder(os.Stdout).Encode(d)
	}
	fmt.Printf("%s %s %d (daf yomi cycle %d, day %d)\n", d.Tractate, d.Hebrew, d.Daf, d.Cycle, d.Index+1)
	return nil
}

func cmdOmer(args []string) error {
	fs := flag.NewFlagSet("omer", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	cf := parseCommon(fs)
	fs.Usage = func() { fmt.Fprintln(os.Stderr, "usage: zmanim omer [YYYY-MM-DD] [--json]") }
	fa, pa := splitArgs(args, map[string]bool{"json": true})
	if err := fs.Parse(fa); err != nil {
		return err
	}
	var h hebrew.Date
	if len(pa) == 0 {
		loc, _ := time.LoadLocation("Asia/Jerusalem")
		t := time.Now().In(loc)
		h = hebrew.GregorianToHebrew(hebrew.GregorianDate{Year: t.Year(), Month: int(t.Month()), Day: t.Day()})
	} else {
		t, err := time.Parse("2006-01-02", pa[0])
		if err != nil {
			return err
		}
		h = hebrew.GregorianToHebrew(hebrew.GregorianDate{Year: t.Year(), Month: int(t.Month()), Day: t.Day()})
	}
	n := observance.OmerCount(h)
	if cf.jsonOut {
		return json.NewEncoder(os.Stdout).Encode(map[string]any{
			"hebrew": h.String(), "omer": n,
			"shmita": observance.IsShmita(h.Year), "yovel": observance.IsYovelCandidate(h.Year),
		})
	}
	if n > 0 {
		fmt.Printf("%s: Omer %d of 49\n", h, n)
	} else {
		fmt.Printf("%s: not in Omer period\n", h)
	}
	if observance.IsShmita(h.Year) {
		fmt.Println("Shmita year")
	}
	return nil
}

func cmdYahrzeit(args []string) error {
	fs := flag.NewFlagSet("yahrzeit", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	years := fs.Int("years", 5, "number of upcoming occurrences")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: zmanim yahrzeit <D Month YYYY> [--years N] [--json]")
	}
	cf := parseCommon(fs)
	fa, pa := splitArgs(args, map[string]bool{"json": true})
	if err := fs.Parse(fa); err != nil {
		return err
	}
	if len(pa) == 0 {
		return fmt.Errorf("yahrzeit needs a Hebrew date like '10 Tevet 5780'")
	}
	h, err := parseHebrewDate(strings.Join(pa, " "))
	if err != nil {
		return err
	}
	if _, ok := hebrew.ToAbsolute(h); !ok {
		return fmt.Errorf("invalid Hebrew date %v", h)
	}
	type occ struct {
		Hebrew    string `json:"hebrew"`
		Gregorian string `json:"gregorian"`
	}
	var out []occ
	for i := 1; i <= *years; i++ {
		y := h.Year + i
		yh := observance.YahrzeitInYear(h, y)
		g, _ := hebrew.HebrewToGregorian(yh)
		out = append(out, occ{yh.String(), fmt.Sprintf("%04d-%02d-%02d", g.Year, g.Month, g.Day)})
	}
	if cf.jsonOut {
		return json.NewEncoder(os.Stdout).Encode(out)
	}
	for _, o := range out {
		fmt.Printf("%-22s %s\n", o.Hebrew, o.Gregorian)
	}
	return nil
}

func cmdLearning(args []string) error {
	fs := flag.NewFlagSet("learning", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	cf := parseCommon(fs)
	cycle := fs.String("cycle", "", "limit to one cycle: "+strings.Join(learning.CycleIDs(), ", "))
	israel := fs.Bool("israel", false, "Israel schedule (Pirkei Avot)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: zmanim learning [YYYY-MM-DD] [--cycle ID] [--israel] [--json]")
	}
	bools := map[string]bool{"json": true, "israel": true}
	fa, pa := splitArgs(args, bools)
	if err := fs.Parse(fa); err != nil {
		return err
	}
	var t time.Time
	var err error
	if len(pa) == 0 {
		t = time.Now()
	} else {
		t, err = time.Parse("2006-01-02", pa[0])
		if err != nil {
			return err
		}
	}
	readings := learning.ForDateIL(t, *israel)
	dyf := observance.DafYomiFor(t)
	readings = append(readings, learning.Reading{
		Cycle: "daf-yomi", Name: "Daf Yomi",
		Details: fmt.Sprintf("%s %d (cycle %d)", dyf.Tractate, dyf.Daf, dyf.Cycle),
	})
	dw := observance.DafWeeklyFor(t)
	readings = append(readings, learning.Reading{
		Cycle: "daf-weekly", Name: "Daf-a-Week",
		Details: fmt.Sprintf("%s %d", dw.Tractate, dw.Daf),
	})
	if *cycle != "" {
		filtered := readings[:0]
		for _, r := range readings {
			if r.Cycle == *cycle {
				filtered = append(filtered, r)
			}
		}
		if len(filtered) == 0 {
			return fmt.Errorf("unknown cycle %q (want one of: %s)", *cycle, strings.Join(learning.CycleIDs(), ", "))
		}
		readings = filtered
	}
	if cf.jsonOut {
		return json.NewEncoder(os.Stdout).Encode(map[string]any{
			"date": t.Format("2006-01-02"), "readings": readings,
		})
	}
	fmt.Printf("%s\n", t.Format("2006-01-02"))
	for _, r := range readings {
		fmt.Printf("  %-14s %s\n", r.Name+":", r.Details)
	}
	return nil
}

func cmdHachama(args []string) error {
	fs := flag.NewFlagSet("hachama", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	cf := parseCommon(fs)
	year := fs.Int("year", 0, "Hebrew year")
	next := fs.Bool("next", false, "next occurrence from today")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: zmanim hachama [--year N | --next] [--json]")
	}
	fa, _ := splitArgs(args, map[string]bool{"json": true, "next": true})
	if err := fs.Parse(fa); err != nil {
		return err
	}
	var h hebrew.Date
	var ok bool
	if *next || *year == 0 {
		// --next or no arguments: next occurrence from today.
		loc, _ := time.LoadLocation("Asia/Jerusalem")
		t := time.Now().In(loc)
		today := hebrew.GregorianToHebrew(hebrew.GregorianDate{Year: t.Year(), Month: int(t.Month()), Day: t.Day()})
		h, ok = observance.NextHachama(today)
	} else {
		h, ok = observance.HachamaForYear(*year)
	}
	if !ok {
		return fmt.Errorf("no Birkat HaChama in that range")
	}
	g, _ := observance.HachamaGregorian(h)
	if cf.jsonOut {
		return json.NewEncoder(os.Stdout).Encode(map[string]any{
			"hebrew": h.String(), "gregorian": g.Format("2006-01-02"),
		})
	}
	fmt.Printf("Birkat HaChama: %s (%s)\n", h, g.Format("2006-01-02"))
	return nil
}

func cmdCities(args []string) error {
	fs := flag.NewFlagSet("cities", flag.ContinueOnError)
	limit := fs.Int("limit", 20, "max results")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: zmanim cities [name-or-country substring] [--limit N] [--json]")
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	q := strings.Join(fs.Args(), " ")
	if q == "" {
		fmt.Fprintln(os.Stderr, "usage: zmanim cities <name-or-country substring> [--limit N] [--json]")
		return fmt.Errorf("missing search text")
	}
	res := geo.Search(q, *limit)
	if *jsonOut {
		return json.NewEncoder(os.Stdout).Encode(res)
	}
	if len(res) == 0 {
		fmt.Printf("no cities matching %q\n", q)
		return nil
	}
	for _, c := range res {
		fmt.Printf("%-28s %-2s %-4s %-20s %9.4f %10.4f  %-20s pop %d\n",
			c.Name, c.CC, c.Region, c.Country, c.Lat, c.Lon, c.TZ, c.Pop)
	}
	return nil
}

func cmdZmanim(args []string) error {
	fs := flag.NewFlagSet("zmanim", flag.ContinueOnError)
	cf := parseCommon(fs)
	opinion := fs.String("opinion", "gra", "opinion: gra|mga|mga-72|ahavat-shalom|ateret-torah")
	methods := fs.String("methods", "", "comma-separated method IDs (default: common set)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: zmanim zmanim [YYYY-MM-DD] [--lat --lon --tz] [--opinion gra] [--methods a,b] [--json]")
	}
	fa, pa := splitArgs(args, map[string]bool{"json": true})
	if err := fs.Parse(fa); err != nil {
		return err
	}
	op, ok := zmanim.OpinionByID(*opinion)
	if !ok {
		return fmt.Errorf("unknown opinion %q (see zmanim methods)", *opinion)
	}
	p, cityDesc, err := cf.place()
	if err != nil {
		return err
	}
	t, err := parseDate(firstOrEmpty(pa), p.Loc)
	if err != nil {
		return err
	}
	day := zmanim.NewEngine(p, t, op).Compute()

	// Default method set.
	ids := []string{
		"sunrise", "sunset", "solar-noon",
		"alos-16.1", "misheyakir-11.5", "misheyakir-10.2",
		"sof-zman-shema", "sof-zman-tefila", "chatzot",
		"mincha-gedola", "mincha-ketana", "plag",
		"tzeit-7.083", "tzeit-8.5", "tzeit-rabbeinu-tam",
		"candle-lighting-18", "havdalah",
	}
	if *methods != "" {
		ids = strings.Split(*methods, ",")
	}
	out := map[string]any{
		"date": t.Format("2006-01-02"), "tz": p.Loc.String(),
		"lat": p.Lat, "lon": p.Lon, "opinion": op.ID,
		"zmanim": map[string]string{},
	}
	if cityDesc != "" {
		out["city"] = cityDesc
	}
	zm := out["zmanim"].(map[string]string)
	fmt.Fprintf(os.Stderr, "# opinion %s (%s)\n", op.ID, op.Name)
	for _, id := range ids {
		if tt, ok := zmanim.ComputeMethod(day, id); ok {
			zm[id] = tt.Format("15:04:05")
		} else {
			zm[id] = "n/a"
		}
	}
	if cf.jsonOut {
		return json.NewEncoder(os.Stdout).Encode(out)
	}
	for _, id := range ids {
		m, _ := zmanim.MethodByID(id)
		name := id
		if m != nil {
			name = m.Name
		}
		fmt.Printf("%-38s %s\n", name, zm[id])
	}
	return nil
}

func cmdMethods(args []string) error {
	fs := flag.NewFlagSet("methods", flag.ContinueOnError)
	fs.Usage = func() { fmt.Fprintln(os.Stderr, "usage: zmanim methods [--json]") }
	jsonOut := fs.Bool("json", false, "")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *jsonOut {
		return json.NewEncoder(os.Stdout).Encode(zmanim.Registry())
	}
	for _, m := range zmanim.Registry() {
		fmt.Printf("%-24s %-42s %s\n", m.ID, m.Name, m.Category)
	}
	return nil
}

func cmdExplain(args []string) error {
	fs := flag.NewFlagSet("explain", flag.ContinueOnError)
	fs.Usage = func() { fmt.Fprintln(os.Stderr, "usage: zmanim explain <method-id> [--json]") }
	jsonOut := fs.Bool("json", false, "")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("explain needs a method id")
	}
	m, ok := zmanim.MethodByID(fs.Arg(0))
	if !ok {
		return fmt.Errorf("unknown method %q", fs.Arg(0))
	}
	if *jsonOut {
		return json.NewEncoder(os.Stdout).Encode(m)
	}
	fmt.Printf("%s (%s)\n  Hebrew: %s\n  Category: %s\n  Formula: %s\n  Sources: %s\n",
		m.Name, m.ID, m.Hebrew, m.Category, m.Formula, m.Sources)
	return nil
}

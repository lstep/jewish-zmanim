// Package solar implements solar position and rise/set calculations using
// the NOAA solar calculator algorithm (equations from Meeus, Astronomical
// Algorithms). Sunrise/sunset use zenith 90.833 deg = 50' (34' refraction +
// 16' semidiameter). Degree-based times use zenith = 90 + depression.
package solar

import (
	"errors"
	"math"
	"time"
)

// Place is a location for solar calculations.
type Place struct {
	Lat  float64 // degrees, +north
	Lon  float64 // degrees, +east
	Elev float64 // meters above sea level (horizon dip adjustment)
	Loc  *time.Location
}

// ErrNoEvent is returned when the sun never reaches the requested
// depression (polar day/night) on the given date.
var ErrNoEvent = errors.New("solar event does not occur on this date")

const deg = math.Pi / 180

// dayOfYear returns the 1-based day of year for t in its location.
func dayOfYear(t time.Time) int {
	start := time.Date(t.Year(), 1, 1, 0, 0, 0, 0, t.Location())
	return int(t.Sub(start).Hours()/24) + 1
}

// solarParams returns equation of time (minutes) and declination (radians)
// for the fractional year gamma derived from t.
func solarParams(t time.Time) (eqtimeMin, declRad float64) {
	n := dayOfYear(t)
	gamma := 2 * math.Pi / 365 * (float64(n) - 1)
	gammaDeg := gamma / deg
	_ = gammaDeg
	c := func(x float64) float64 { return math.Cos(x) }
	s := func(x float64) float64 { return math.Sin(x) }
	eqtimeMin = 229.18 * (0.000075 + 0.001868*c(gamma) - 0.032077*s(gamma) -
		0.014615*c(2*gamma) - 0.040849*s(2*gamma))
	declRad = 0.006918 - 0.399912*c(gamma) + 0.070257*s(gamma) -
		0.006758*c(2*gamma) + 0.000907*s(2*gamma) -
		0.002697*c(3*gamma) + 0.00148*s(3*gamma)
	return
}

// horizonDip returns the geometric horizon dip in degrees for elevation
// in meters (approx sqrt(2h/R)).
func horizonDip(elevM float64) float64 {
	if elevM <= 0 {
		return 0
	}
	return math.Sqrt(2*elevM/6371000) / deg
}

// crossMinutes computes the UTC minute-of-day for the sun crossing
// `zenithDeg` on the UTC day containing t, when it occurs.
// haDeg is the signed hour angle in degrees.
func crossMinutes(p Place, t time.Time, zenithDeg float64, morning bool) (float64, bool) {
	eq, decl := solarParams(t)
	lat := p.Lat * deg
	z := zenithDeg * deg
	cosHa := math.Cos(z)/(math.Cos(lat)*math.Cos(decl)) - math.Tan(lat)*math.Tan(decl)
	if cosHa < -1 || cosHa > 1 {
		return 0, false
	}
	ha := math.Acos(cosHa) / deg
	if !morning {
		ha = -ha
	}
	// UTC minutes: 720 - 4*(lon + ha) - eqtime  (lon positive east)
	return 720 - 4*(p.Lon+ha) - eq, true
}

// noonUTC returns solar noon in UTC minutes for the given UTC day.
func noonUTC(p Place, t time.Time) float64 {
	eq, _ := solarParams(t)
	return 720 - 4*p.Lon - eq
}

// utcToLocal converts UTC minutes-of-day (may be <0 or >1440) on the UTC
// day of t into a local time.Time.
func utcToLocal(p Place, t time.Time, utcMin float64) time.Time {
	day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	return time.Unix(day.Unix()+int64(utcMin*60), 0).UTC().In(p.Loc)
}

// RiseSet returns sunrise and sunset on the local date of t for the given
// zenith (e.g. 90.8333 for netz/shkiah, 90+angle for twilight times).
// Elevation dip lowers the effective horizon for rise/set zeniths.
func RiseSet(p Place, t time.Time, zenithDeg float64) (sunrise, sunset time.Time, err error) {
	z := zenithDeg
	if elev := p.Elev; elev > 0 {
		z -= horizonDip(elev)
	}
	// Evaluate on the local date; check the UTC day and neighbours so
	// events just across midnight land correctly.
	lt := t.In(p.Loc)
	base := time.Date(lt.Year(), lt.Month(), lt.Day(), 12, 0, 0, 0, p.Loc)
	wantY, wantM, wantD := lt.Date()

	tryDay := func(d time.Time) (sr, ss time.Time, ok bool) {
		u := d.UTC()
		m1, ok1 := crossMinutes(p, u, z, true)
		m2, ok2 := crossMinutes(p, u, z, false)
		if !ok1 || !ok2 {
			return time.Time{}, time.Time{}, false
		}
		// Candidate instants on this UTC day and neighbours.
		for _, cand := range []struct {
			min  float64
			morn bool
		}{{m1, true}, {m1 + 1440, true}, {m1 - 1440, true},
			{m2, false}, {m2 + 1440, false}, {m2 - 1440, false}} {
			lt2 := utcToLocal(p, u, cand.min)
			y, mo, da := lt2.Date()
			if y != wantY || mo != wantM || da != wantD {
				continue
			}
			if cand.morn && (sr.IsZero() || lt2.Before(sr)) {
				sr = lt2
			}
			if !cand.morn && (ss.IsZero() || lt2.After(ss)) {
				ss = lt2
			}
		}
		return sr, ss, !sr.IsZero() && !ss.IsZero()
	}

	// Candidate UTC days: the local date's noon +/- 1 day covers all
	// longitude/timezone offsets.
	for _, delta := range []int{-1, 0, 1, 2} {
		d := base.AddDate(0, 0, delta)
		if sr, ss, ok := tryDay(d); ok {
			return sr, ss, nil
		}
	}
	return time.Time{}, time.Time{}, ErrNoEvent
}

// SolarNoon returns local apparent solar noon for the local date of t.
func SolarNoon(p Place, t time.Time) (time.Time, error) {
	lt := t.In(p.Loc)
	base := time.Date(lt.Year(), lt.Month(), lt.Day(), 12, 0, 0, 0, p.Loc).UTC()
	n := noonUTC(p, base)
	res := utcToLocal(p, base, n)
	// Solar noon can fall on adjacent local date near date line; keep as-is.
	return res, nil
}

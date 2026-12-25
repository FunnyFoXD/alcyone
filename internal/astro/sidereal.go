// Package astro provides calculations for a sky map.
package astro

import (
	"math"
	"time"
)

// Mean sidereal angle swept in 24 hours in the linear GMST model.
const siderealDegreesPerDay = 360.98564736629

// durationForSiderealAngle converts a signed change in hour angle to elapsed time.
func durationForSiderealAngle(degrees float64) time.Duration {
	days := degrees / siderealDegreesPerDay
	return time.Duration(days * float64(24*time.Hour))
}

// JulianDate returns a Julian date using UTC and uniform 86400-second days.
func JulianDate(t time.Time) float64 {
	const unixEpochJD = 2440587.5
	seconds := float64(t.Unix()) + float64(t.Nanosecond())/1e9
	return unixEpochJD + seconds/86400
}

// LocalSiderealDegrees estimates local mean sidereal time in [0, 360).
// Longitude is positive east of Greenwich. We approximate UT1 with UTC.
func LocalSiderealDegrees(t time.Time, longitudeDeg float64) float64 {
	// Linear approximation near J2000, with angles in degrees.
	// https://www.pp.rhul.ac.uk/~cowan/ph290/notes.pdf (eq. 2.20)
	days := JulianDate(t) - 2451545.0
	gmst := 280.46061837 + siderealDegreesPerDay*days
	return wrapDegrees(gmst + longitudeDeg)
}

// HourAngleDegrees returns the signed angle in [-180, 180), positive west.
// Use mean right ascension for the date of observation, in degrees.
func HourAngleDegrees(lstDeg, raDeg float64) float64 {
	return wrapDegrees(lstDeg-raDeg+180) - 180
}

func wrapDegrees(deg float64) float64 {
	deg = math.Mod(deg, 360)
	if deg < 0 {
		deg += 360
	}
	// Adding 360 to a tiny negative angle can round to 360. Normalize -0 too.
	if deg == 360 || deg == 0 {
		return 0
	}
	return deg
}

package astro

import "time"

// NearestUpperTransit estimates the upper meridian crossing (hour angle zero)
// closest to the given time. Both angles are in degrees, with east positive
// for longitude. The star's mean right ascension for the date is held fixed.
// If two transits are equally close, it returns the later one.
func NearestUpperTransit(at time.Time, longitudeDeg, raDeg float64) time.Time {
	return nearestTransit(at, longitudeDeg, raDeg)
}

// NearestLowerTransit estimates the lower meridian crossing (hour angle 180°)
// closest to the given time, even if the star is below the horizon.
// It uses the same angle and tie conventions as NearestUpperTransit.
func NearestLowerTransit(at time.Time, longitudeDeg, raDeg float64) time.Time {
	// H = LST - RA, so the lower transit occurs at LST = RA + 180°.
	return nearestTransit(at, longitudeDeg, raDeg+180)
}

func nearestTransit(at time.Time, longitudeDeg, targetLSTDeg float64) time.Time {
	lst := LocalSiderealDegrees(at, longitudeDeg)

	// The signed difference in [-180°, 180°) selects the nearest crossing.
	// A positive difference means that the target has already passed.
	pastTargetDeg := HourAngleDegrees(lst, targetLSTDeg)
	return at.Add(durationForSiderealAngle(-pastTargetDeg))
}

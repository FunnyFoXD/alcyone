package astro

import (
	"math"
	"time"
)

// RiseSetAroundTransit estimates the rise before upperTransit and the set
// after it for a star with fixed coordinates. Both angles are in degrees.
// Times use the geometric horizon, ignoring refraction and terrain.
// If ClassifyHorizon returns anything other than RisesAndSets, both times
// are zero and ok is false.
func RiseSetAroundTransit(upperTransit time.Time, latitudeDeg, declinationDeg float64) (rise, set time.Time, ok bool) {
	if ClassifyHorizon(latitudeDeg, declinationDeg) != RisesAndSets {
		return time.Time{}, time.Time{}, false
	}

	// Solving U = 0 gives cos(H) = -tan(latitude) * tan(declination).
	latitude := latitudeDeg * radiansPerDegree
	declination := declinationDeg * radiansPerDegree
	cosH := -math.Tan(latitude) * math.Tan(declination)

	// Acos gives the positive solution. The star rises at -H and sets at +H.
	hourAngleDeg := math.Acos(cosH) / radiansPerDegree
	offset := durationForSiderealAngle(hourAngleDeg)
	return upperTransit.Add(-offset), upperTransit.Add(offset), true
}

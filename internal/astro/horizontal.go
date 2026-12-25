package astro

import "math"

// HorizontalVector gives the east, north and up components of a direction
// relative to the observer's horizon.
type HorizontalVector struct {
	E, N, U float64
}

// Horizontal expresses v in the local horizon frame at the given latitude
// in degrees, positive north. Both frames share the east axis.
func (v EquatorialVector) Horizontal(latitudeDeg float64) HorizontalVector {
	sinLat, cosLat := math.Sincos(latitudeDeg * radiansPerDegree)
	return HorizontalVector{
		E: v.Y,
		N: -v.X*sinLat + v.Z*cosLat,
		U: v.X*cosLat + v.Z*sinLat,
	}
}

// AnglesDegrees returns altitude in [-90, 90] and azimuth measured eastward
// from north in [0, 360). At the zenith or nadir, azimuthDefined is false
// and the azimuth value should be ignored.
func (v HorizontalVector) AnglesDegrees() (altitude, azimuth float64, azimuthDefined bool) {
	horizontal := math.Hypot(v.E, v.N)
	// Using both legs of the triangle preserves small offsets from the zenith.
	altitude = math.Atan2(v.U, horizontal) / radiansPerDegree

	// A rotation can leave a tiny horizontal component from float64 roundoff.
	const verticalTolerance = 1e-15
	if horizontal <= verticalTolerance*math.Abs(v.U) {
		return altitude, 0, false
	}

	azimuth = wrapDegrees(math.Atan2(v.E, v.N) / radiansPerDegree)
	return altitude, azimuth, true
}

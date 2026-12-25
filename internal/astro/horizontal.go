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
	// Azimuth runs from north toward east.
	return sphericalAnglesDegrees(v.N, v.E, v.U)
}

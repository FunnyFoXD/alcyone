package astro

import "math"

const radiansPerDegree = math.Pi / 180

// EquatorialVector describes a direction in the local equatorial frame.
// X points to the celestial equator at hour angle zero, Y points east,
// and Z points to the north celestial pole.
type EquatorialVector struct {
	X, Y, Z float64
}

// EquatorialDirection returns a unit vector for the given hour angle
// and declination, both in degrees.
func EquatorialDirection(hourAngleDeg, declinationDeg float64) EquatorialVector {
	sinH, cosH := math.Sincos(hourAngleDeg * radiansPerDegree)
	sinDec, cosDec := math.Sincos(declinationDeg * radiansPerDegree)

	// cosDec is the length of the projection onto the equatorial plane.
	return EquatorialVector{
		X: cosDec * cosH,
		Y: -cosDec * sinH, // Hour angle increases westward, opposite to Y.
		Z: sinDec,
	}
}

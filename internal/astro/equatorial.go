package astro

import "math"

const radiansPerDegree = math.Pi / 180

// J2000Vector describes a direction relative to the mean equator and
// equinox of J2000. X points to the equinox, Y to right ascension 90°
// on the equator, and Z to the north celestial pole of J2000.
type J2000Vector struct {
	X, Y, Z float64
}

// J2000Direction returns a unit vector from J2000 right ascension and
// declination, both in degrees. It does not apply precession.
func J2000Direction(raDeg, declinationDeg float64) J2000Vector {
	x, y, z := equatorialComponents(raDeg, declinationDeg)
	return J2000Vector{X: x, Y: y, Z: z}
}

// EquatorialVector describes a direction in the local equatorial frame.
// X points to the celestial equator at hour angle zero, Y points east,
// and Z points to the north celestial pole.
type EquatorialVector struct {
	X, Y, Z float64
}

// EquatorialDirection returns a unit vector for the given hour angle
// and declination, both in degrees.
func EquatorialDirection(hourAngleDeg, declinationDeg float64) EquatorialVector {
	// Hour angle increases westward, opposite to right ascension.
	x, y, z := equatorialComponents(-hourAngleDeg, declinationDeg)
	return EquatorialVector{X: x, Y: y, Z: z}
}

// eastwardDeg is measured from the frame's X axis toward its Y axis.
func equatorialComponents(eastwardDeg, declinationDeg float64) (x, y, z float64) {
	sinAngle, cosAngle := math.Sincos(eastwardDeg * radiansPerDegree)
	sinDec, cosDec := math.Sincos(declinationDeg * radiansPerDegree)

	// cosDec is the length of the projection onto the equatorial plane.
	return cosDec * cosAngle, cosDec * sinAngle, sinDec
}

// sphericalAnglesDegrees measures latitude above the XY plane and longitude
// from +X toward +Y. The caller chooses the axes for its coordinate system.
func sphericalAnglesDegrees(x, y, z float64) (latitude, longitude float64, longitudeDefined bool) {
	projection := math.Hypot(x, y)
	// Both legs of the triangle preserve small offsets from the pole.
	latitude = math.Atan2(z, projection) / radiansPerDegree

	// A rotation can leave a tiny projection at the pole through roundoff.
	const poleTolerance = 1e-15
	if projection <= poleTolerance*math.Abs(z) {
		return latitude, 0, false
	}
	longitude = wrapDegrees(math.Atan2(y, x) / radiansPerDegree)
	return latitude, longitude, true
}

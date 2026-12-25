package astro

import "math"

// HorizonStatus describes a star's position relative to the geometric
// horizon over a full sidereal day, ignoring refraction and terrain.
type HorizonStatus uint8

const (
	InvalidCoordinates HorizonStatus = iota
	RisesAndSets
	AlwaysAboveHorizon
	AlwaysBelowHorizon
	TouchesAtLowerTransit // Above the horizon except at its minimum.
	TouchesAtUpperTransit // Below the horizon except at its maximum.
	AlwaysOnHorizon
)

// ClassifyHorizon uses latitude and declination in degrees, positive north.
// Both must be in [-90, 90]. The star's declination is held fixed.
func ClassifyHorizon(latitudeDeg, declinationDeg float64) HorizonStatus {
	if math.IsNaN(latitudeDeg) || math.IsNaN(declinationDeg) ||
		math.Abs(latitudeDeg) > 90 || math.Abs(declinationDeg) > 90 {
		return InvalidCoordinates
	}

	minAltitude := math.Abs(latitudeDeg+declinationDeg) - 90
	maxAltitude := 90 - math.Abs(latitudeDeg-declinationDeg)

	// Allow for float64 roundoff when the two angles add up to 90 degrees.
	const toleranceDeg = 1e-12
	minOnHorizon := math.Abs(minAltitude) <= toleranceDeg
	maxOnHorizon := math.Abs(maxAltitude) <= toleranceDeg
	switch {
	case minOnHorizon && maxOnHorizon:
		return AlwaysOnHorizon
	case minOnHorizon:
		return TouchesAtLowerTransit
	case maxOnHorizon:
		return TouchesAtUpperTransit
	case minAltitude > 0:
		return AlwaysAboveHorizon
	case maxAltitude < 0:
		return AlwaysBelowHorizon
	default:
		return RisesAndSets
	}
}

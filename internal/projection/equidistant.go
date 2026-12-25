// Package projection maps local sky directions to points on a flat chart.
package projection

import (
	"math"

	"github.com/FunnyFoXD/alcyone/internal/astro"
)

// Point is relative to the chart center, in units of the horizon radius.
// X increases to the right and Y increases downward.
type Point struct {
	X, Y float64
}

// Equidistant projects a horizontal direction onto a north-up sky chart.
// The zenith is at the center and the horizon is the unit circle.
// Equal angular steps from the zenith give equal steps along a radius.
// It returns false for directions below the horizon and for the zero vector.
func Equidistant(v astro.HorizontalVector) (Point, bool) {
	if v.U < 0 {
		return Point{}, false
	}

	horizontal := math.Hypot(v.E, v.N)
	if horizontal == 0 {
		// The zenith maps to the center. A zero vector has no direction.
		return Point{}, v.U > 0
	}

	// Measure the angle from the vertical. The horizon is pi/2 radians away.
	zenithDistance := math.Atan2(horizontal, v.U)
	radius := zenithDistance / (math.Pi / 2)

	// Looking up, east is left and north is up. Keep only the direction
	// of the horizontal projection and give it the new radius.
	return Point{
		X: -radius * (v.E / horizontal),
		Y: -radius * (v.N / horizontal),
	}, true
}

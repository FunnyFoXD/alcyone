package astro

import (
	"math"
	"time"
)

// TrackPoint is a star's direction at one instant.
type TrackPoint struct {
	Time      time.Time
	Direction HorizontalVector
}

// RiseSetTrack samples the visible arc of a star with fixed coordinates.
// The first, middle and last points are rise, upper transit and set.
// Stars without two horizon crossings have no rise-to-set arc.
func RiseSetTrack(upperTransit time.Time, latitudeDeg, declinationDeg float64) []TrackPoint {
	_, set, ok := RiseSetAroundTransit(upperTransit, latitudeDeg, declinationDeg)
	if !ok {
		return nil
	}

	// Divide each half into equal intervals so transit is always a sample.
	const maxStep = 5 * time.Minute
	half := set.Sub(upperTransit)
	steps := int(math.Ceil(float64(half) / float64(maxStep)))
	track := make([]TrackPoint, 2*steps+1)
	for i := -steps; i <= steps; i++ {
		offset := half * time.Duration(i) / time.Duration(steps)
		// At upper transit H = 0. Only the time since transit matters here.
		h := siderealDegreesPerDay * float64(offset) / float64(24*time.Hour)
		v := EquatorialDirection(h, declinationDeg).Horizontal(latitudeDeg)
		if i == -steps || i == steps {
			// Both endpoints satisfy U = 0 by definition, even after roundoff.
			v.U = 0
		}
		track[i+steps] = TrackPoint{Time: upperTransit.Add(offset), Direction: v}
	}
	return track
}

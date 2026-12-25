package svg

import (
	"fmt"
	"math"
	"time"

	"github.com/FunnyFoXD/alcyone/internal/astro"
	"github.com/FunnyFoXD/alcyone/internal/projection"
)

type trackPoint struct {
	X, Y float64
}

type trackEvent struct {
	trackPoint
	Time time.Time
}

type arrow struct {
	trackPoint
	Angle float64
}

type trackData struct {
	Points             []trackPoint
	Rise, Transit, Set trackEvent
	Arrows             []arrow
}

func projectTrack(track []astro.TrackPoint, zone *time.Location) (*trackData, error) {
	n := len(track)
	if n < 3 || n%2 == 0 {
		return nil, fmt.Errorf("svg: expected an odd number of track points including rise, transit and set, got %d", n)
	}
	points := make([]trackPoint, n)
	for i, sample := range track {
		p, visible := projection.Equidistant(sample.Direction)
		if !visible {
			return nil, fmt.Errorf("svg: track point %d is outside the visible sky", i)
		}
		points[i].X, points[i].Y = pixels(p)
	}
	event := func(i int) trackEvent {
		return trackEvent{points[i], track[i].Time.In(zone).Round(time.Second)}
	}
	arc := &trackData{
		Points:  points,
		Rise:    event(0),
		Transit: event(n / 2),
		Set:     event(n - 1),
	}
	// Follow the local tangent in screen coordinates on each side of transit.
	if n >= 5 {
		for _, i := range []int{n / 4, n - 1 - n/4} {
			a, b := points[i-1], points[i+1]
			angle := math.Atan2(b.Y-a.Y, b.X-a.X) * 180 / math.Pi
			arc.Arrows = append(arc.Arrows, arrow{points[i], angle})
		}
	}
	return arc, nil
}

// Package svg draws a single star on a circular sky chart.
package svg

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"math"
	"text/template"
	"time"

	"github.com/FunnyFoXD/alcyone/internal/astro"
	"github.com/FunnyFoXD/alcyone/internal/projection"
)

// Observation pairs a local sky direction with the labels for the chart.
type Observation struct {
	Star, Location string
	Time           time.Time
	Direction      astro.HorizontalVector
	Track          []astro.TrackPoint // Optional rise-to-set arc from astro.RiseSetTrack.
}

// chartData adds the display coordinates and labels used by the template.
type chartData struct {
	Observation
	X, Y     float64
	Visible  bool
	Altitude float64
	Azimuth  string
	Arc      *trackData
}

//go:embed chart.svg.tmpl
var chartTemplate string

var chart = template.Must(template.New("chart").Parse(chartTemplate))

// pixels maps the unit disk to the 600 by 600 viewBox in chart.svg.tmpl.
// The projection already has east on the left and north at the top.
func pixels(p projection.Point) (x, y float64) {
	const center, radius = 300, 260
	return center + radius*p.X, center + radius*p.Y
}

// Render writes a standalone SVG. A star below the horizon has no marker.
func Render(w io.Writer, obs Observation) error {
	if obs.Direction == (astro.HorizontalVector{}) {
		return errors.New("svg: missing star direction")
	}

	point, visible := projection.Equidistant(obs.Direction)
	alt, az, defined := obs.Direction.AnglesDegrees()
	data := chartData{
		Observation: obs,
		Visible:     visible,
		Altitude:    alt,
		Azimuth:     "—",
	}
	if visible {
		data.X, data.Y = pixels(point)
	}
	if len(obs.Track) > 0 {
		arc, err := projectTrack(obs.Track, obs.Time.Location())
		if err != nil {
			return err
		}
		data.Arc = arc
	}
	if defined {
		// At display precision a direction just west of north can round to 360°.
		az = math.Mod(math.Round(az*100)/100, 360)
		data.Azimuth = fmt.Sprintf("%.2f°", az)
	}
	return chart.Execute(w, data)
}

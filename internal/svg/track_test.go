package svg

import (
	"bytes"
	"encoding/xml"
	"strings"
	"testing"
	"time"

	"github.com/FunnyFoXD/alcyone/internal/astro"
)

func TestRenderTrackAfterSet(t *testing.T) {
	// Compute the arc in UTC, then label the chart in the observer's time zone.
	upper := time.Date(2026, time.December, 24, 18, 20, 56, 476_000_000, time.UTC)
	obs := Observation{
		Star: "Alcyone", Location: "Innopolis",
		Time:      upper.Add(12 * time.Hour).In(time.FixedZone("MSK", 3*3600)),
		Direction: astro.HorizontalVector{U: -1},
		Track:     astro.RiseSetTrack(upper, 55.74982, 24.18678),
	}
	var buf bytes.Buffer
	if err := Render(&buf, obs); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Description string `xml:"desc"`
		Line        struct {
			Points string `xml:"points,attr"`
		} `xml:"g>polyline"`
	}
	if err := xml.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), `id="star"`) || !strings.Contains(buf.String(), "Below the horizon") {
		t.Error("the current star should be hidden after set")
	}
	for _, event := range []string{"24 Dec at 12:37:17 MSK", "21:20:56", "25 Dec at 06:04:36 MSK"} {
		if !strings.Contains(doc.Description, event) {
			t.Errorf("missing event %q in %q", event, doc.Description)
		}
	}
	points := strings.Fields(doc.Line.Points)
	if len(points) != len(obs.Track) || len(points) < 3 {
		t.Fatalf("got %d polyline points for %d samples", len(points), len(obs.Track))
	}
	for i, want := range map[int]string{
		0:               "121.74,110.73",
		len(points) / 2: "300.00,391.18",
		len(points) - 1: "478.26,110.73",
	} {
		if points[i] != want {
			t.Errorf("point %d = %s, want %s", i, points[i], want)
		}
	}
}

func TestRenderRejectsBrokenTrack(t *testing.T) {
	up := astro.TrackPoint{Direction: astro.HorizontalVector{U: 1}}
	down := astro.TrackPoint{Direction: astro.HorizontalVector{U: -1}}
	for _, track := range [][]astro.TrackPoint{{up}, {up, up, up, up}, {up, down, up}} {
		var buf bytes.Buffer
		err := Render(&buf, Observation{Direction: up.Direction, Track: track})
		if err == nil || buf.Len() != 0 {
			t.Errorf("expected an error before drawing invalid track %v", track)
		}
	}
}

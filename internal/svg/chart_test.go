package svg

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"github.com/FunnyFoXD/alcyone/internal/astro"
	"github.com/FunnyFoXD/alcyone/internal/projection"
)

func TestPixels(t *testing.T) {
	for _, tc := range []struct {
		point projection.Point
		x, y  float64
	}{
		{projection.Point{}, 300, 300},
		{projection.Point{X: -1}, 40, 300},
		{projection.Point{X: 1}, 560, 300},
		{projection.Point{Y: -1}, 300, 40},
		{projection.Point{Y: 1}, 300, 560},
		{projection.Point{X: -0.125, Y: 0.5}, 267.5, 430},
	} {
		x, y := pixels(tc.point)
		if x != tc.x || y != tc.y {
			t.Errorf("pixels(%+v) = (%g, %g), want (%g, %g)", tc.point, x, y, tc.x, tc.y)
		}
	}
}

func TestRender(t *testing.T) {
	for _, tc := range []struct {
		name      string
		direction astro.HorizontalVector
		visible   bool
		x, y      float64
		azimuth   string
	}{
		{"east horizon", astro.HorizontalVector{E: 1}, true, 40, 300, "90.00°"},
		{"just west of north", astro.HorizontalVector{N: 1, E: -1e-6}, true, 300, 40, "0.00°"},
		{"zenith", astro.HorizontalVector{U: 1}, true, 300, 300, "—"},
		{"below horizon", astro.HorizontalVector{N: -0.8, U: -0.6}, false, 0, 0, "180.00°"},
		{"nadir", astro.HorizontalVector{U: -1}, false, 0, 0, "—"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			obs := Observation{Star: "A & B", Location: "<sky>", Direction: tc.direction}
			var buf bytes.Buffer
			if err := Render(&buf, obs); err != nil {
				t.Fatal(err)
			}

			var doc struct {
				XMLName     xml.Name `xml:"http://www.w3.org/2000/svg svg"`
				Title       string   `xml:"title"`
				Description string   `xml:"desc"`
				Circles     []struct {
					ID string  `xml:"id,attr"`
					X  float64 `xml:"cx,attr"`
					Y  float64 `xml:"cy,attr"`
				} `xml:"circle"`
			}
			if err := xml.Unmarshal(buf.Bytes(), &doc); err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(doc.Title, "A & B over <sky>") {
				t.Errorf("unexpected title %q", doc.Title)
			}
			if !strings.Contains(doc.Description, "azimuth "+tc.azimuth) {
				t.Errorf("unexpected description %q", doc.Description)
			}
			found := false
			for _, c := range doc.Circles {
				if c.ID == "star" {
					found = true
					if c.X != tc.x || c.Y != tc.y {
						t.Errorf("star at (%g, %g), want (%g, %g)", c.X, c.Y, tc.x, tc.y)
					}
				}
			}
			if found != tc.visible {
				t.Errorf("star visible = %t, want %t", found, tc.visible)
			}
		})
	}
}

func TestRenderMissingDirection(t *testing.T) {
	if err := Render(io.Discard, Observation{}); err == nil {
		t.Fatal("expected an error for a zero vector")
	}
}

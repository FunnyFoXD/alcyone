package projection

import (
	"math"
	"testing"

	"github.com/FunnyFoXD/alcyone/internal/astro"
)

func TestEquidistant(t *testing.T) {
	const sin45 = math.Sqrt2 / 2
	for _, tc := range []struct {
		name string
		v    astro.HorizontalVector
		want Point
	}{
		{"zenith", astro.HorizontalVector{U: 1}, Point{}},
		{"north", astro.HorizontalVector{N: 1}, Point{Y: -1}},
		{"east", astro.HorizontalVector{E: 1}, Point{X: -1}},
		{"south", astro.HorizontalVector{N: -1}, Point{Y: 1}},
		{"west", astro.HorizontalVector{E: -1}, Point{X: 1}},
		{"45 degrees above east", astro.HorizontalVector{E: sin45, U: sin45}, Point{X: -0.5}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := Equidistant(tc.v)
			if !ok {
				t.Fatal("expected a point on the chart")
			}
			checkPoint(t, got, tc.want, 1e-12)
		})
	}
}

func TestEquidistantRejectsDirections(t *testing.T) {
	for _, v := range []astro.HorizontalVector{
		{E: math.Sqrt(3) / 2, U: -0.5},
		{U: -1},
		{},
	} {
		if p, ok := Equidistant(v); ok {
			t.Errorf("projected %+v to %+v, expected no point", v, p)
		}
	}
}

func TestEquidistantMeridianSymmetry(t *testing.T) {
	const latitude, declination = 55.74982, 24.18678
	before, okBefore := Equidistant(astro.EquatorialDirection(-15, declination).Horizontal(latitude))
	after, okAfter := Equidistant(astro.EquatorialDirection(15, declination).Horizontal(latitude))
	if !okBefore || !okAfter {
		t.Fatal("expected both directions on the chart")
	}
	checkPoint(t, after, Point{X: -before.X, Y: before.Y}, 1e-12)
}

func TestAlcyoneInnopolis(t *testing.T) {
	const latitude, declination = 55.74982, 24.18678
	// Hour angles from astro.TestAlcyoneInnopolis and angles from the README.
	for _, tc := range []struct {
		msk                          string
		hourAngle, altitude, azimuth float64
	}{
		{"20:21", -15.026, 56.56, 154.58},
		{"21:21", 0.015, 58.44, 180.03},
		{"02:51", 82.741, 23.80, 278.50},
	} {
		t.Run(tc.msk, func(t *testing.T) {
			v := astro.EquatorialDirection(tc.hourAngle, declination).Horizontal(latitude)
			got, ok := Equidistant(v)
			if !ok {
				t.Fatal("expected Alcyone above the horizon")
			}
			t.Logf("X %+.5f  Y %+.5f", got.X, got.Y)

			// Check the vector calculation independently using polar coordinates.
			radius := (90 - tc.altitude) / 90
			sinAz, cosAz := math.Sincos(tc.azimuth * math.Pi / 180)
			want := Point{X: -radius * sinAz, Y: -radius * cosAz}
			// Allow for reference angles rounded to 0.01 degrees.
			checkPoint(t, got, want, 0.0002)
		})
	}
}

func checkPoint(t *testing.T, got, want Point, tolerance float64) {
	t.Helper()
	distance := math.Hypot(got.X-want.X, got.Y-want.Y)
	if math.IsNaN(distance) || distance > tolerance {
		t.Errorf("got %+v, want %+v within %g", got, want, tolerance)
	}
}

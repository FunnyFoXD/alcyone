package main

import (
	"math"
	"testing"
	"time"

	"github.com/FunnyFoXD/alcyone/internal/astro"
)

func TestAlcyoneMarkerUsesObservationTime(t *testing.T) {
	at := time.Date(2026, time.December, 24, 21, 21, 0, 0, msk)
	obs := mustAlcyone(t, at)
	alt, az, defined := obs.Direction.AnglesDegrees()
	// Spherical formulas with the same linear GMST model. This precision
	// distinguishes the marker's coordinates from those at local midnight.
	const wantAlt, wantAz = 58.43696426, 180.02566543
	maxError := max(math.Abs(alt-wantAlt), math.Abs(az-wantAz))
	if !defined || math.IsNaN(maxError) || maxError > 1e-7 {
		t.Errorf("at 21:21 MSK: got alt %.9f°, az %.9f° (defined %t)", alt, az, defined)
	}
}

func TestAlcyoneCoordinateFrames(t *testing.T) {
	at := time.Date(2026, time.December, 24, 21, 21, 0, 0, msk)
	obs := mustAlcyone(t, at)
	if len(obs.Track) == 0 {
		t.Fatal("expected a rise-to-set track for Alcyone")
	}
	transit := obs.Track[len(obs.Track)/2].Time

	// Deliberately combine J2000 coordinates with mean sidereal time of date.
	lst := astro.LocalSiderealDegrees(at, longitude)
	h := astro.HourAngleDegrees(lst, raJ2000)
	mixed := astro.EquatorialDirection(h, decJ2000).Horizontal(latitude)
	mixedTransit := astro.NearestUpperTransit(midnight, longitude, raJ2000)

	// Both predictions are now unit vectors in the same local horizon frame.
	v := obs.Direction
	dot := v.E*mixed.E + v.N*mixed.N + v.U*mixed.U
	separation := math.Acos(dot) * 180 / math.Pi
	early := transit.Sub(mixedTransit)
	t.Logf("upper transit (MSK): mean of date %s, mixed %s (%.2f s early)",
		transit.Format("15:04:05.000"), mixedTransit.Format("15:04:05.000"), early.Seconds())
	t.Logf("angular separation at 21:21 MSK: %.4f°", separation)

	if math.IsNaN(separation) || math.Abs(separation-0.376) > 0.001 {
		t.Errorf("angular separation = %g°, want about 0.376°", separation)
	}
	if math.Abs(early.Seconds()-96.27) > 0.1 {
		t.Errorf("transit shift = %v, want about 96.27s early", early)
	}
}

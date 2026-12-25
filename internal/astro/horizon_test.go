package astro

import (
	"math"
	"testing"
)

func TestClassifyHorizon(t *testing.T) {
	const innopolis, alcyone = 55.74982, 24.18678
	for _, tc := range []struct {
		name                  string
		latitude, declination float64
		want                  HorizonStatus
	}{
		{"Alcyone in Innopolis", innopolis, alcyone, RisesAndSets},
		{"northern star", innopolis, 60, AlwaysAboveHorizon},
		{"southern star", innopolis, -60, AlwaysBelowHorizon},
		{"touches from above", innopolis, 34.25018, TouchesAtLowerTransit},
		{"touches from below", innopolis, -34.25018, TouchesAtUpperTransit},
		{"Alcyone at 70 north", 70, alcyone, AlwaysAboveHorizon},
		{"Alcyone at 70 south", -70, alcyone, AlwaysBelowHorizon},
		{"Alcyone at northern limit", 65.81322, alcyone, TouchesAtLowerTransit},
		{"Alcyone at southern limit", -65.81322, alcyone, TouchesAtUpperTransit},
		{"southern circumpolar star", -50, -60, AlwaysAboveHorizon},
		{"equatorial observer", 0, -89, RisesAndSets},
		{"celestial pole at equator", 0, 90, AlwaysOnHorizon},
		{"celestial equator at pole", -90, 0, AlwaysOnHorizon},
		{"constant positive altitude", 90, 10, AlwaysAboveHorizon},
		{"constant negative altitude", 90, -10, AlwaysBelowHorizon},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ClassifyHorizon(tc.latitude, tc.declination)
			if got != tc.want {
				t.Errorf("ClassifyHorizon(%g, %g) = %v, want %v", tc.latitude, tc.declination, got, tc.want)
			}
		})
	}
}

func TestClassifyHorizonNearTangency(t *testing.T) {
	const latitude, limit = 55.74982, 34.25018
	// A rounding error in the angle sum should not turn a touch into a crossing.
	for _, direction := range []float64{0, 180} {
		dec := math.Nextafter(90, direction) - latitude
		if got := ClassifyHorizon(latitude, dec); got != TouchesAtLowerTransit {
			t.Errorf("declination %.17g: got %v, want a touch at lower transit", dec, got)
		}
	}
	if ClassifyHorizon(latitude, limit-1e-8) != RisesAndSets {
		t.Error("expected two crossings just south of the limit")
	}
	if ClassifyHorizon(latitude, limit+1e-8) != AlwaysAboveHorizon {
		t.Error("expected no setting just north of the limit")
	}
}

func TestClassifyHorizonInvalidCoordinates(t *testing.T) {
	for _, invalid := range []float64{-91, 91, math.Inf(1), math.NaN()} {
		if ClassifyHorizon(invalid, 0) != InvalidCoordinates || ClassifyHorizon(0, invalid) != InvalidCoordinates {
			t.Errorf("accepted coordinate %v", invalid)
		}
	}
}

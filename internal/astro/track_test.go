package astro

import (
	"testing"
	"time"
)

func TestAlcyoneRiseSetTrack(t *testing.T) {
	const latitude, longitude = 55.74982, 48.74754
	const ra, declination = 57.27337, 24.18678
	midnight := time.Date(2026, time.December, 25, 0, 0, 0, 0, time.FixedZone("MSK", 3*3600))
	upper := NearestUpperTransit(midnight, longitude, ra)
	rise, set, _ := RiseSetAroundTransit(upper, latitude, declination)
	track := RiseSetTrack(upper, latitude, declination)
	if len(track) < 3 || len(track)%2 == 0 {
		t.Fatalf("want two halves sharing the transit point, got %d points", len(track))
	}
	last := len(track) - 1
	if !track[0].Time.Equal(rise) || !track[last/2].Time.Equal(upper) || !track[last].Time.Equal(set) {
		t.Fatal("track must include the exact rise, upper transit and set times")
	}
	if track[0].Direction.U != 0 || track[last].Direction.U != 0 {
		t.Fatal("both endpoints must be on the geometric horizon")
	}

	step := set.Sub(rise) / time.Duration(last)
	t.Logf("%d points, %v between samples", len(track), step.Round(time.Millisecond))
	for i, point := range track {
		if i > 0 {
			dt := point.Time.Sub(track[i-1].Time)
			if dt <= 0 || dt > 5*time.Minute || (dt-step).Abs() > time.Nanosecond {
				t.Fatalf("unexpected interval %v at point %d", dt, i)
			}
		}
		if i > 0 && i < last && point.Direction.U <= 0 {
			t.Fatalf("point %d is not above the horizon", i)
		}

		// Compare the transit-relative angle to a fresh LST calculation.
		h := HourAngleDegrees(LocalSiderealDegrees(point.Time, longitude), ra)
		want := EquatorialDirection(h, declination).Horizontal(latitude)
		checkClose(t, point.Direction.E, want.E, 1e-8)
		checkClose(t, point.Direction.N, want.N, 1e-8)
		checkClose(t, point.Direction.U, want.U, 1e-8)
	}
}

func TestRiseSetTrackWithoutCrossings(t *testing.T) {
	upper := time.Date(2026, time.December, 24, 21, 21, 0, 0, time.UTC)
	for _, dec := range []float64{-60, -34.25018, 34.25018, 60} {
		if got := RiseSetTrack(upper, 55.74982, dec); got != nil {
			t.Errorf("declination %g: expected no rise-to-set arc, got %d points", dec, len(got))
		}
	}
}

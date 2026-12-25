package astro

import (
	"math"
	"testing"
	"time"
)

func TestAlcyoneRiseSet(t *testing.T) {
	const latitude, longitude = 55.74982, 48.74754
	const ra, declination = 57.27337, 24.18678
	msk := time.FixedZone("MSK", 3*3600)
	at := time.Date(2026, time.December, 25, 2, 51, 0, 0, msk)
	upper := NearestUpperTransit(at, longitude, ra)
	rise, set, ok := RiseSetAroundTransit(upper, latitude, declination)
	if !ok {
		t.Fatal("expected Alcyone to cross the horizon twice")
	}
	if !rise.Before(upper) || upper.Sub(rise) != set.Sub(upper) {
		t.Fatal("expected rise and set to bracket upper transit symmetrically")
	}
	t.Logf("upper transit %s, above horizon %v", upper.Format("02 Jan 15:04:05 MST"), set.Sub(rise).Round(time.Second))

	up := func(at time.Time) float64 {
		h := HourAngleDegrees(LocalSiderealDegrees(at, longitude), ra)
		return EquatorialDirection(h, declination).Horizontal(latitude).U
	}

	// Reference times from bisecting altitude = 0 using the USNO GMST formula
	// with TT ≈ UT1 ≈ UTC. https://aa.usno.navy.mil/faq/GAST
	for _, tc := range []struct {
		name          string
		got, want     time.Time
		wantH, wantAz float64
		rising        bool
	}{
		{"rise", rise, time.Date(2026, time.December, 24, 9, 37, 16, 992_000_000, time.UTC), -131.27294, 43.28269, true},
		{"set", set, time.Date(2026, time.December, 25, 3, 4, 35, 954_000_000, time.UTC), 131.27294, 316.71731, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got.Sub(tc.want).Abs() > 100*time.Millisecond || tc.got.Location() != msk {
				t.Fatalf("got %v, want about %v", tc.got, tc.want.In(msk))
			}
			h := HourAngleDegrees(LocalSiderealDegrees(tc.got, longitude), ra)
			alt, az, defined := EquatorialDirection(h, declination).Horizontal(latitude).AnglesDegrees()
			if !defined {
				t.Fatal("expected a defined azimuth at the horizon")
			}
			t.Logf("%s  H %+.5f°  azimuth %.5f°", tc.got.Format("02 Jan 15:04:05.000 MST"), h, az)
			checkClose(t, h, tc.wantH, 1e-5)
			checkClose(t, alt, 0, 1e-6)
			checkClose(t, az, tc.wantAz, 1e-5)

			before, after := up(tc.got.Add(-time.Minute)), up(tc.got.Add(time.Minute))
			rising := before < 0 && after > 0
			setting := before > 0 && after < 0
			if (tc.rising && !rising) || (!tc.rising && !setting) {
				t.Errorf("unexpected crossing: U before = %f, after = %f", before, after)
			}
		})
	}
}

func TestRiseSetAtEquator(t *testing.T) {
	upper := time.Date(2026, time.December, 24, 12, 0, 0, 0, time.UTC)
	rise, set, ok := RiseSetAroundTransit(upper, 0, -60)
	if !ok {
		t.Fatal("expected two horizon crossings")
	}
	// At the equator each crossing is a quarter of a sidereal day from transit.
	checkClose(t, upper.Sub(rise).Seconds(), 21541.023, 0.001)
	checkClose(t, set.Sub(upper).Seconds(), 21541.023, 0.001)
}

func TestRiseSetNoCrossings(t *testing.T) {
	upper := time.Date(2026, time.December, 24, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name                  string
		latitude, declination float64
	}{
		{"always above", 55.74982, 60},
		{"always below", 55.74982, -60},
		{"touches at lower transit", 55.74982, 34.25018},
		{"touches at upper transit", 55.74982, -34.25018},
		{"observer at pole", -90, 0},
		{"celestial pole on horizon", 0, 90},
		{"undefined declination", 55.74982, math.NaN()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rise, set, ok := RiseSetAroundTransit(upper, tc.latitude, tc.declination)
			if ok || !rise.IsZero() || !set.IsZero() {
				t.Errorf("unexpected rise %v, set %v, ok %t", rise, set, ok)
			}
		})
	}
}

package astro

import (
	"math"
	"testing"
	"time"
)

func TestAlcyoneUpperTransit(t *testing.T) {
	const latitude, longitude = 55.74982, 48.74754
	const ra, declination = 57.27337, 24.18678
	msk := time.FixedZone("MSK", 3*3600)
	at := time.Date(2026, time.December, 24, 21, 21, 0, 0, msk)

	// Solving LST = RA with the USNO GMST formula gives 18:20:56.474 UTC.
	// https://aa.usno.navy.mil/faq/GAST (TT ≈ UT1 ≈ UTC)
	want := time.Date(2026, time.December, 24, 18, 20, 56, 474_000_000, time.UTC)
	transit := NearestUpperTransit(at, longitude, ra)
	if transit.Sub(want).Abs() > 100*time.Millisecond || transit.Location() != msk {
		t.Fatalf("got %v, want about %v", transit, want.In(msk))
	}
	fromEarlier := NearestUpperTransit(at.Add(-time.Hour), longitude, ra)
	if fromEarlier.Sub(transit).Abs() > time.Millisecond {
		t.Errorf("different transits from 20:21 and 21:21: %v and %v", fromEarlier, transit)
	}

	h := HourAngleDegrees(LocalSiderealDegrees(transit, longitude), ra)
	alt, az, defined := EquatorialDirection(h, declination).Horizontal(latitude).AnglesDegrees()
	t.Logf("%s  H %+.7f°  altitude %.5f°  azimuth %.5f°", transit.Format("02 Jan 15:04:05.000 MST"), h, alt, az)
	checkClose(t, h, 0, 1e-6)
	checkClose(t, alt, 90-math.Abs(latitude-declination), 1e-8)
	if !defined {
		t.Fatal("expected a defined azimuth south of the zenith")
	}
	checkClose(t, az, 180, 1e-5)

	for _, dt := range []time.Duration{-10 * time.Minute, 10 * time.Minute} {
		sideH := HourAngleDegrees(LocalSiderealDegrees(transit.Add(dt), longitude), ra)
		sideAlt, _, _ := EquatorialDirection(sideH, declination).Horizontal(latitude).AnglesDegrees()
		if sideAlt >= alt {
			t.Errorf("altitude at offset %v = %f°, want less than %f°", dt, sideAlt, alt)
		}
	}
}

func TestAlcyoneLowerTransit(t *testing.T) {
	const latitude, longitude = 55.74982, 48.74754
	const ra, declination = 57.27337, 24.18678
	msk := time.FixedZone("MSK", 3*3600)
	at := time.Date(2026, time.December, 25, 2, 51, 0, 0, msk)

	// Solving LST = RA + 180° with the USNO GMST formula (TT ≈ UT1 ≈ UTC).
	// https://aa.usno.navy.mil/faq/GAST
	want := time.Date(2026, time.December, 25, 6, 18, 58, 519_000_000, time.UTC)
	lower := NearestLowerTransit(at, longitude, ra)
	if lower.Sub(want).Abs() > 100*time.Millisecond || lower.Location() != msk {
		t.Fatalf("got %v, want about %v", lower, want.In(msk))
	}
	upper := NearestUpperTransit(at, longitude, ra)
	checkClose(t, lower.Sub(upper).Seconds(), 43082.045, 0.001)

	h := HourAngleDegrees(LocalSiderealDegrees(lower, longitude), ra)
	alt, az, defined := EquatorialDirection(h, declination).Horizontal(latitude).AnglesDegrees()
	t.Logf("%s  H %+.7f°  altitude %.5f°  since upper %v", lower.Format("02 Jan 15:04:05.000 MST"), h, alt, lower.Sub(upper))
	// Roundoff can put the star on either side of the ±180° boundary.
	checkClose(t, math.Abs(h), 180, 1e-6)
	checkClose(t, alt, -10.06340, 1e-8)
	if !defined {
		t.Fatal("expected a defined azimuth below the northern horizon")
	}
	checkClose(t, math.Min(az, 360-az), 0, 1e-5)

	for _, dt := range []time.Duration{-10 * time.Minute, 10 * time.Minute} {
		sideH := HourAngleDegrees(LocalSiderealDegrees(lower.Add(dt), longitude), ra)
		sideAlt, _, _ := EquatorialDirection(sideH, declination).Horizontal(latitude).AnglesDegrees()
		if sideAlt <= alt {
			t.Errorf("altitude at offset %v = %f°, want more than %f°", dt, sideAlt, alt)
		}
	}
}

func TestLowerTransitAltitude(t *testing.T) {
	const latitude, longitude, ra = 55.74982, 48.74754, 57.27337
	at := time.Date(2026, time.December, 25, 6, 0, 0, 0, time.UTC)
	// Stars with the same RA cross the meridian together at different heights.
	lower := NearestLowerTransit(at, longitude, ra)
	h := HourAngleDegrees(LocalSiderealDegrees(lower, longitude), ra)
	for _, tc := range []struct {
		name                      string
		declination, wantAltitude float64
	}{
		{"Alcyone", 24.18678, -10.06340},
		{"touches the horizon", 90 - latitude, 0},
		{"circumpolar", 60, 25.74982},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := EquatorialDirection(h, tc.declination).Horizontal(latitude)
			alt, _, _ := v.AnglesDegrees()
			checkClose(t, alt, tc.wantAltitude, 1e-10)
		})
	}
}

func TestNearestTransitWrap(t *testing.T) {
	at := time.Date(2026, time.December, 25, 0, 1, 0, 0, time.UTC)
	// Choose a longitude where LST is zero, just after civil midnight.
	longitude := -LocalSiderealDegrees(at, 0)
	for _, tc := range []struct {
		name             string
		upperRA, lowerRA float64
		wantSeconds      float64
	}{
		{"on the meridian", 0, 180, 0},
		{"before transit", 1, 181, 239.345},
		{"transit on the previous date", 359, 179, -239.345},
		{"half a sidereal day away choose the future", 180, 0, 43082.045},
	} {
		t.Run(tc.name, func(t *testing.T) {
			upper := NearestUpperTransit(at, longitude, tc.upperRA)
			lower := NearestLowerTransit(at, longitude, tc.lowerRA)
			checkClose(t, upper.Sub(at).Seconds(), tc.wantSeconds, 0.001)
			checkClose(t, lower.Sub(at).Seconds(), tc.wantSeconds, 0.001)
		})
	}
}

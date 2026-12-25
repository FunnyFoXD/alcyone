package astro

import (
	"math"
	"testing"
	"time"
)

func TestJulianDate(t *testing.T) {
	checkClose(t, JulianDate(time.Unix(0, 0)), 2440587.5, 1e-8)
	noon := time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC)
	checkClose(t, JulianDate(noon), 2451545.0, 1e-8)
	checkClose(t, JulianDate(noon.Add(6*time.Hour)), 2451545.25, 1e-8)
}

func TestAlcyoneInnopolis(t *testing.T) {
	const latitude, longitude = 55.74982, 48.74754
	alcyone := J2000Direction(56.87115, 24.10514)
	msk := time.FixedZone("MSK", 3*3600)

	// Reference LST and hour angle from the USNO GMST formula, using UT1 ≈ UTC.
	// https://aa.usno.navy.mil/faq/GAST
	// Reference angles for the geometric horizon are rounded to 0.01°.
	for _, tc := range []struct {
		at                        time.Time
		wantLST, wantH            float64
		wantAltitude, wantAzimuth float64
	}{
		{time.Date(2026, 12, 24, 20, 21, 0, 0, msk), 42.247, -15.026, 56.56, 154.58},
		{time.Date(2026, 12, 24, 21, 21, 0, 0, msk), 57.288, 0.015, 58.44, 180.03},
		{time.Date(2026, 12, 25, 2, 51, 0, 0, msk), 140.014, 82.741, 23.80, 278.50},
	} {
		mean, ok := alcyone.MeanOfDate(tc.at)
		if !ok || !mean.RADefined {
			t.Fatalf("%s: expected mean coordinates for Alcyone", tc.at)
		}
		lst := LocalSiderealDegrees(tc.at, longitude)
		h := HourAngleDegrees(lst, mean.RADeg)
		v := EquatorialDirection(h, mean.DeclinationDeg).Horizontal(latitude)
		alt, az, ok := v.AnglesDegrees()
		t.Logf("%s  JD(UTC) %.5f  RA %.8f°  Dec %+.8f°  LST %.3f°  H %+.3f°  alt %.2f°  az %.2f°",
			tc.at.Format("02 Jan 15:04 MST"), JulianDate(tc.at), mean.RADeg, mean.DeclinationDeg, lst, h, alt, az)
		checkClose(t, lst, tc.wantLST, 0.001)
		checkClose(t, h, tc.wantH, 0.001)
		checkClose(t, alt, tc.wantAltitude, 0.005)
		if !ok {
			t.Errorf("%s: expected a defined azimuth", tc.at)
			continue
		}
		checkClose(t, az, tc.wantAzimuth, 0.005)
	}
}

func TestSameInstant(t *testing.T) {
	msk := time.FixedZone("MSK", 3*3600)
	local := time.Date(2026, 12, 25, 2, 51, 0, 0, msk)
	utc := time.Date(2026, 12, 24, 23, 51, 0, 0, time.UTC)
	checkClose(t, JulianDate(local), 2461399.49375, 1e-8)
	checkClose(t, JulianDate(local), JulianDate(utc), 1e-8)
}

func TestHourAngleWrap(t *testing.T) {
	checkClose(t, HourAngleDegrees(1, 359), 2, 1e-8)
	checkClose(t, HourAngleDegrees(359, 1), -2, 1e-8)
	checkClose(t, HourAngleDegrees(180, 0), -180, 1e-8)
}

func checkClose(t *testing.T, got, want, tolerance float64) {
	t.Helper()
	if math.IsNaN(got) || math.Abs(got-want) > tolerance {
		t.Errorf("got %.9f, want %.9f ± %g", got, want, tolerance)
	}
}

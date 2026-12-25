package astro

import (
	"math"
	"testing"
	"time"
)

func TestPrecessionAtJ2000(t *testing.T) {
	p := precessionAnglesAt(2451545.0)
	if p != (precessionAngles{}) {
		t.Errorf("angles at J2000 = %+v, want zero", p)
	}
	got := p.matrix()
	want := rotationMatrix{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	if got != want {
		t.Errorf("zero angles gave %v, want the identity matrix", got)
	}
}

func TestPrecessionAnglesAt(t *testing.T) {
	for _, tc := range []struct {
		name string
		jdTT float64
		want precessionAngles
	}{
		{
			"one Julian century before J2000", 2415020.0,
			precessionAngles{zetaDeg: -0.640537282778, thetaDeg: -0.556859921389, zDeg: -0.640317117500},
		},
		{
			"2026-12-24 18:00 TT", 2461399.25,
			precessionAngles{zetaDeg: 0.172841016100, thetaDeg: 0.150200139770, zDeg: 0.172857047009},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := precessionAnglesAt(tc.jdTT)
			t.Logf("zeta %.10f°  theta %.10f°  z %.10f°", got.zetaDeg, got.thetaDeg, got.zDeg)
			checkClose(t, got.zetaDeg, tc.want.zetaDeg, 1e-12)
			checkClose(t, got.thetaDeg, tc.want.thetaDeg, 1e-12)
			checkClose(t, got.zDeg, tc.want.zDeg, 1e-12)
		})
	}
}

func TestPrecessionMatrixERFA(t *testing.T) {
	// Independent reference for IAU 1976 precession from J2000 to MJD 50123.9999 TT.
	// https://github.com/liberfa/erfa/blob/master/src/t_erfa_c.c#L5869
	got := precessionAnglesAt(2400000.5 + 50123.9999).matrix()
	want := rotationMatrix{
		{0.9999995504328351, 0.0008696632209480961, 0.0003779153474959888},
		{-0.0008696632209485112, 0.9999996218428561, -0.0000001643284776111886},
		{-0.0003779153474950335, -0.0000001643306746147367, 0.9999999285899790},
	}
	for i := range want {
		for j := range want[i] {
			checkClose(t, got[i][j], want[i][j], 1e-14)
		}
	}
}

func TestPrecessionGeometry(t *testing.T) {
	// Exaggerate the angles and keep zeta and z distinct to catch a swap.
	p := precessionAngles{zetaDeg: 20, thetaDeg: 30, zDeg: 40}
	m := p.matrix()

	t.Run("common node", func(t *testing.T) {
		// The same node has RA 90° - zeta in J2000 and 90° + z in the new frame.
		node := J2000Direction(90-p.zetaDeg, 0)
		x, y, z := m.apply(node.X, node.Y, node.Z)
		ra := math.Atan2(y, x) / radiansPerDegree
		checkClose(t, ra, 90+p.zDeg, 1e-12)
		checkClose(t, z, 0, 1e-12)
	})

	t.Run("new north pole", func(t *testing.T) {
		// The pole is theta away from the old pole on the meridian at -zeta.
		pole := J2000Direction(-p.zetaDeg, 90-p.thetaDeg)
		x, y, z := m.apply(pole.X, pole.Y, pole.Z)
		checkClose(t, x, 0, 1e-12)
		checkClose(t, y, 0, 1e-12)
		checkClose(t, z, 1, 1e-12)
	})
}

func TestAlcyonePrecession(t *testing.T) {
	// Keep the reference instant at 2026-12-24 18:00 TT.
	at := time.Date(2026, time.December, 24, 17, 58, 50, 816000000, time.UTC)
	v := J2000Direction(56.87115, 24.10514)
	got, ok := v.MeanOfDate(at)
	if !ok || !got.RADefined {
		t.Fatal("expected mean coordinates for Alcyone")
	}
	t.Logf("mean of date: RA %.8f°  Dec %+.8f°", got.RADeg, got.DeclinationDeg)

	// Reference from the spherical precession equations at JD 2461399.25 TT.
	checkClose(t, got.RADeg, 57.27336401662, 1e-10)
	checkClose(t, got.DeclinationDeg, 24.18678599303, 1e-10)
}

func TestMeanOfDateAtJ2000(t *testing.T) {
	epoch := time.Date(2000, time.January, 1, 11, 58, 55, 816000000, time.UTC)
	for _, tc := range []struct {
		name            string
		ra, dec, wantRA float64
		defined         bool
	}{
		{"negative RA", -1, -30, 359, true},
		{"full turn", 360, 0, 0, true},
		{"north pole", 73, 90, 0, false},
		{"south pole", 201, -90, 0, false},
		{"near the pole", 135, 90 - 1e-7, 135, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := J2000Direction(tc.ra, tc.dec).MeanOfDate(epoch)
			if !ok || got.RADefined != tc.defined {
				t.Fatalf("got %+v, ok=%t, want valid coordinates with RADefined=%t", got, ok, tc.defined)
			}
			checkClose(t, got.DeclinationDeg, tc.dec, 1e-12)
			if tc.defined {
				checkClose(t, got.RADeg, tc.wantRA, 1e-12)
			}
		})
	}
}

func TestMeanOfDateCrossesZero(t *testing.T) {
	at := time.Date(2026, time.December, 24, 18, 21, 0, 0, time.UTC)
	got, ok := J2000Direction(359.9, -10).MeanOfDate(at)
	if !ok || !got.RADefined {
		t.Fatal("expected a defined right ascension across the equinox")
	}
	checkClose(t, got.RADeg, 0.24566519838, 1e-10)
	checkClose(t, got.DeclinationDeg, -9.84979974708, 1e-10)
}

func TestMeanOfDatePoleMoves(t *testing.T) {
	at := time.Date(2026, time.December, 24, 17, 58, 50, 816000000, time.UTC)
	p := precessionAnglesAt(2461399.25) // 18:00 TT
	// The old pole is now theta degrees away from the pole of date.
	old, ok := J2000Direction(0, 90).MeanOfDate(at)
	if !ok || !old.RADefined {
		t.Fatal("expected a defined RA for the J2000 pole in the new frame")
	}
	checkClose(t, old.DeclinationDeg, 90-p.thetaDeg, 1e-12)

	pole := J2000Direction(-p.zetaDeg, 90-p.thetaDeg)
	current, ok := pole.MeanOfDate(at)
	if !ok || current.RADefined {
		t.Fatal("expected valid coordinates with undefined RA at the pole of date")
	}
	checkClose(t, current.DeclinationDeg, 90, 1e-12)
}

func TestMeanOfDateInvalidInputs(t *testing.T) {
	v := J2000Direction(56.87115, 24.10514)
	start := time.Date(1972, time.January, 1, 0, 0, 0, 0, time.UTC)
	for _, at := range []time.Time{start.Add(-time.Nanosecond), taiUTCExpires} {
		if _, ok := v.MeanOfDate(at); ok {
			t.Errorf("unexpected coordinates outside the UTC table at %v", at)
		}
	}
	for _, invalid := range []J2000Vector{{}, {X: math.NaN()}, {Z: math.Inf(1)}} {
		if _, ok := invalid.MeanOfDate(start); ok {
			t.Errorf("unexpected coordinates for invalid direction %+v", invalid)
		}
	}
}

func TestAlcyonePrecessionTimeScale(t *testing.T) {
	at := time.Date(2026, time.December, 24, 18, 21, 0, 0, time.UTC)
	jdTT, ok := JulianDateTT(at)
	if !ok {
		t.Fatal("missing TAI − UTC offset")
	}
	v := J2000Direction(56.87115, 24.10514)
	xTT, yTT, zTT := precessionAnglesAt(jdTT).matrix().apply(v.X, v.Y, v.Z)
	checkClose(t, xTT*xTT+yTT*yTT+zTT*zTT, 1, 1e-12)
	// Deliberately substitute UTC for TT in the precession calculation.
	xUTC, yUTC, zUTC := precessionAnglesAt(JulianDate(at)).matrix().apply(v.X, v.Y, v.Z)

	// The chord avoids loss of precision in acos for nearly parallel vectors.
	chord := math.Hypot(math.Hypot(xTT-xUTC, yTT-yUTC), zTT-zUTC)
	arcsec := 2 * math.Asin(chord/2) / radiansPerDegree * 3600
	t.Logf("UTC instead of TT in precession: %.9f arcsec", arcsec)
	checkClose(t, arcsec, 0.000109996, 1e-8)
}

package astro

import (
	"math"
	"testing"
)

func TestEquatorialVectorHorizontal(t *testing.T) {
	const innopolis = 55.74982
	for _, tc := range []struct {
		name                             string
		hourAngle, declination, latitude float64
		want                             HorizontalVector
	}{
		{"east horizon", -90, 0, innopolis, HorizontalVector{E: 1}},
		{"west horizon", 90, 0, innopolis, HorizontalVector{E: -1}},
		{"zenith", 0, innopolis, innopolis, HorizontalVector{U: 1}},
		{"north pole from equator", 0, 90, 0, HorizontalVector{N: 1}},
		{"upper meridian at 30 north", 0, 0, 30, HorizontalVector{N: -0.5, U: math.Sqrt(3) / 2}},
		{"upper meridian at 30 south", 0, 0, -30, HorizontalVector{N: 0.5, U: math.Sqrt(3) / 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := EquatorialDirection(tc.hourAngle, tc.declination)
			got := v.Horizontal(tc.latitude)
			checkClose(t, got.E, tc.want.E, 1e-12)
			checkClose(t, got.N, tc.want.N, 1e-12)
			checkClose(t, got.U, tc.want.U, 1e-12)
		})
	}
}

func TestAlcyoneHorizontalSymmetry(t *testing.T) {
	// Alcyone in Innopolis at 20:21 MSK on 24 Dec 2026 and at the opposite hour angle.
	const latitude, declination, hourAngle = 55.74982, 24.18678, -15.026
	before := EquatorialDirection(hourAngle, declination).Horizontal(latitude)
	after := EquatorialDirection(-hourAngle, declination).Horizontal(latitude)
	t.Logf("H %+.3f°  E %+.6f  N %+.6f  U %+.6f", hourAngle, before.E, before.N, before.U)

	checkClose(t, before.E*before.E+before.N*before.N+before.U*before.U, 1, 1e-12)
	checkClose(t, after.E, -before.E, 1e-12)
	checkClose(t, after.N, before.N, 1e-12)
	checkClose(t, after.U, before.U, 1e-12)

	altBefore, azBefore, okBefore := before.AnglesDegrees()
	altAfter, azAfter, okAfter := after.AnglesDegrees()
	if !okBefore || !okAfter {
		t.Fatal("expected a defined azimuth on both sides of the meridian")
	}
	checkClose(t, altAfter, altBefore, 1e-12)
	checkClose(t, azAfter, 360-azBefore, 1e-12)
}

func TestHorizontalAnglesDegrees(t *testing.T) {
	const latitude = 30
	for _, tc := range []struct {
		name                      string
		hourAngle, declination    float64
		wantAltitude, wantAzimuth float64
	}{
		{"north", 0, 60, 60, 0},
		{"east horizon", -90, 0, 0, 90},
		{"south", 0, 0, 60, 180},
		{"west horizon", 90, 0, 0, 270},
		{"below horizon", -180, 0, -60, 0},
		{"near zenith", 0, latitude - 1e-7, 90 - 1e-7, 180},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := EquatorialDirection(tc.hourAngle, tc.declination).Horizontal(latitude)
			alt, az, ok := v.AnglesDegrees()
			if !ok {
				t.Fatal("expected a defined azimuth")
			}
			checkClose(t, alt, tc.wantAltitude, 1e-12)
			checkClose(t, az, tc.wantAzimuth, 1e-12)
		})
	}
}

func TestVerticalAzimuthUndefined(t *testing.T) {
	const latitude = 55.74982
	for _, tc := range []struct {
		name                                 string
		hourAngle, declination, wantAltitude float64
	}{
		{"zenith", 0, latitude, 90},
		{"nadir", -180, -latitude, -90},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := EquatorialDirection(tc.hourAngle, tc.declination).Horizontal(latitude)
			alt, az, ok := v.AnglesDegrees()
			checkClose(t, alt, tc.wantAltitude, 1e-12)
			if ok {
				t.Errorf("got azimuth %g°, want undefined", az)
			}
		})
	}
}

func TestAzimuthNorthRounding(t *testing.T) {
	for _, east := range []float64{math.Copysign(0, -1), -1e-16} {
		v := HorizontalVector{E: east, N: 1}
		_, az, ok := v.AnglesDegrees()
		if !ok || az != 0 || math.Signbit(az) {
			t.Errorf("E=%g: got azimuth %g° (defined %t), want +0°", east, az, ok)
		}
	}
}

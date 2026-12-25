package astro

import (
	"math"
	"testing"
)

func TestJ2000Direction(t *testing.T) {
	for _, tc := range []struct {
		name            string
		ra, declination float64
		want            J2000Vector
	}{
		{"vernal equinox", 0, 0, J2000Vector{1, 0, 0}},
		{"quarter turn east", 90, 0, J2000Vector{0, 1, 0}},
		{"autumnal equinox", 180, 0, J2000Vector{-1, 0, 0}},
		{"three quarters east", 270, 0, J2000Vector{0, -1, 0}},
		{"full turn", 360, 0, J2000Vector{1, 0, 0}},
		{"north celestial pole", 37, 90, J2000Vector{0, 0, 1}},
		{"south celestial pole", 212, -90, J2000Vector{0, 0, -1}},
		{"south of equator", 45, -45, J2000Vector{0.5, 0.5, -math.Sqrt2 / 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := J2000Direction(tc.ra, tc.declination)
			checkClose(t, got.X, tc.want.X, 1e-12)
			checkClose(t, got.Y, tc.want.Y, 1e-12)
			checkClose(t, got.Z, tc.want.Z, 1e-12)
		})
	}
}

func TestAlcyoneJ2000Direction(t *testing.T) {
	const ra, declination = 56.87115, 24.10514
	v := J2000Direction(ra, declination)
	t.Logf("RA %.5f°  Dec %+.5f°  X %.6f  Y %.6f  Z %.6f", ra, declination, v.X, v.Y, v.Z)

	checkClose(t, v.X, 0.498865496, 1e-9)
	checkClose(t, v.Y, 0.764416490, 1e-9)
	checkClose(t, v.Z, 0.408412349, 1e-9)
	checkClose(t, v.X*v.X+v.Y*v.Y+v.Z*v.Z, 1, 1e-12)
}

func TestEquatorialDirection(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		hourAngle, declination float64
		want                   EquatorialVector
	}{
		{"upper meridian", 0, 0, EquatorialVector{1, 0, 0}},
		{"lower meridian", -180, 0, EquatorialVector{-1, 0, 0}},
		{"east", -90, 0, EquatorialVector{0, 1, 0}},
		{"west", 90, 0, EquatorialVector{0, -1, 0}},
		{"north celestial pole", 37, 90, EquatorialVector{0, 0, 1}},
		{"south celestial pole", -37, -90, EquatorialVector{0, 0, -1}},
		{"south of equator", 45, -45, EquatorialVector{0.5, -0.5, -math.Sqrt2 / 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := EquatorialDirection(tc.hourAngle, tc.declination)
			checkClose(t, got.X, tc.want.X, 1e-12)
			checkClose(t, got.Y, tc.want.Y, 1e-12)
			checkClose(t, got.Z, tc.want.Z, 1e-12)
		})
	}
}

func TestAlcyoneEquatorialDirection(t *testing.T) {
	// Alcyone in Innopolis on 24 Dec 2026 at 20:21 MSK.
	const hourAngle, declination = -15.026, 24.18678
	before := EquatorialDirection(hourAngle, declination)
	after := EquatorialDirection(-hourAngle, declination)
	t.Logf("H %+.3f°  X %.6f  Y %+.6f  Z %.6f", hourAngle, before.X, before.Y, before.Z)
	t.Logf("H %+.3f°  X %.6f  Y %+.6f  Z %.6f", -hourAngle, after.X, after.Y, after.Z)

	checkClose(t, before.X*before.X+before.Y*before.Y+before.Z*before.Z, 1, 1e-12)

	// At opposite hour angles only the eastward component changes sign.
	checkClose(t, after.X, before.X, 1e-12)
	checkClose(t, after.Y, -before.Y, 1e-12)
	checkClose(t, after.Z, before.Z, 1e-12)
}

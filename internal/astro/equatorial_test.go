package astro

import (
	"math"
	"testing"
)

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

package astro

import (
	"math"
	"testing"
)

func TestRotationZ(t *testing.T) {
	for _, tc := range []struct {
		name     string
		angle    float64
		in, want [3]float64
	}{
		{"identity", 0, [3]float64{1, 2, 3}, [3]float64{1, 2, 3}},
		{"X to Y", 90, [3]float64{1, 0, 0}, [3]float64{0, 1, 0}},
		{"Y to negative X", 90, [3]float64{0, 1, 0}, [3]float64{-1, 0, 0}},
		{"X to negative Y", -90, [3]float64{1, 0, 0}, [3]float64{0, -1, 0}},
		{"fixed pole", 37, [3]float64{0, 0, 1}, [3]float64{0, 0, 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x, y, z := rotationZ(tc.angle).apply(tc.in[0], tc.in[1], tc.in[2])
			checkClose(t, x, tc.want[0], 1e-12)
			checkClose(t, y, tc.want[1], 1e-12)
			checkClose(t, z, tc.want[2], 1e-12)
		})
	}
}

func TestAlcyoneRotationZ(t *testing.T) {
	const ra, dec, angle = 56.87115, 24.10514, 30.0
	v := J2000Direction(ra, dec)

	// Turn the vector in fixed axes. Only right ascension changes.
	x, y, z := rotationZ(angle).apply(v.X, v.Y, v.Z)
	want := J2000Direction(ra+angle, dec)
	t.Logf("vector +%.0f°: X %.6f  Y %.6f  Z %.6f", angle, x, y, z)
	checkClose(t, x, want.X, 1e-12)
	checkClose(t, y, want.Y, 1e-12)
	checkClose(t, z, want.Z, 1e-12)
	checkClose(t, x*x+y*y+z*z, 1, 1e-12)

	// Undo the rotation.
	inverse := rotationZ(-angle)
	x0, y0, z0 := inverse.apply(x, y, z)
	checkClose(t, x0, v.X, 1e-12)
	checkClose(t, y0, v.Y, 1e-12)
	checkClose(t, z0, v.Z, 1e-12)

	// Turn the axes instead. For a meridian at RA = 30° in the same
	// frame, the angle from the meridian toward the east is RA - LST.
	lx, ly, lz := inverse.apply(v.X, v.Y, v.Z)
	local := EquatorialDirection(HourAngleDegrees(angle, ra), dec)
	t.Logf("axes +%.0f°:   X %.6f  Y %.6f  Z %.6f", angle, lx, ly, lz)
	checkClose(t, lx, local.X, 1e-12)
	checkClose(t, ly, local.Y, 1e-12)
	checkClose(t, lz, local.Z, 1e-12)
}

func TestRotationY(t *testing.T) {
	for _, tc := range []struct {
		name     string
		angle    float64
		in, want [3]float64
	}{
		{"identity", 0, [3]float64{1, 2, 3}, [3]float64{1, 2, 3}},
		{"Z to X", 90, [3]float64{0, 0, 1}, [3]float64{1, 0, 0}},
		{"X to negative Z", 90, [3]float64{1, 0, 0}, [3]float64{0, 0, -1}},
		{"X to Z", -90, [3]float64{1, 0, 0}, [3]float64{0, 0, 1}},
		{"fixed Y axis", 37, [3]float64{0, 1, 0}, [3]float64{0, 1, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x, y, z := rotationY(tc.angle).apply(tc.in[0], tc.in[1], tc.in[2])
			checkClose(t, x, tc.want[0], 1e-12)
			checkClose(t, y, tc.want[1], 1e-12)
			checkClose(t, z, tc.want[2], 1e-12)
		})
	}
}

func TestAlcyoneRotationY(t *testing.T) {
	const ra, dec = 56.87115, 24.10514
	v := J2000Direction(ra, dec)

	// With the same declination but RA = 0, the entire vector lies in XZ.
	// A +30° turn then lowers the declination by exactly 30°.
	t.Run("same declination at RA zero", func(t *testing.T) {
		ref := J2000Direction(0, dec)
		_, _, z := rotationY(30).apply(ref.X, ref.Y, ref.Z)
		checkClose(t, math.Asin(z)/radiansPerDegree, dec-30, 1e-12)
	})

	// A 30° turn of the axes is a -30° turn of the coordinates.
	for _, tc := range []struct {
		name           string
		angle, wantDec float64
	}{
		{"vector +30°", 30, 5.984690},
		{"axes +30°", -30, 37.094270},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x, y, z := rotationY(tc.angle).apply(v.X, v.Y, v.Z)
			checkClose(t, y, v.Y, 1e-12)
			checkClose(t, x*x+y*y+z*z, 1, 1e-12)

			// For a unit vector, Z is the sine of the declination.
			gotDec := math.Asin(z) / radiansPerDegree
			t.Logf("X %.6f  Y %.6f  Z %.6f  Dec %+.6f°", x, y, z, gotDec)
			checkClose(t, gotDec, tc.wantDec, 1e-6)

			x0, y0, z0 := rotationY(-tc.angle).apply(x, y, z)
			checkClose(t, x0, v.X, 1e-12)
			checkClose(t, y0, v.Y, 1e-12)
			checkClose(t, z0, v.Z, 1e-12)
		})
	}
}

func TestRotationOrder(t *testing.T) {
	ry, rz := rotationY(90), rotationZ(90)

	// Start at +Z. Turning about Z leaves the pole fixed, then Y takes it to +X.
	x, y, z := ry.mul(rz).apply(0, 0, 1)
	checkClose(t, x, 1, 1e-12)
	checkClose(t, y, 0, 1e-12)
	checkClose(t, z, 0, 1e-12)

	// Reverse the order: +Z goes to +X, then +X goes to +Y.
	x, y, z = rz.mul(ry).apply(0, 0, 1)
	checkClose(t, x, 0, 1e-12)
	checkClose(t, y, 1, 1e-12)
	checkClose(t, z, 0, 1e-12)
}

func TestRotationCompositionSameAxis(t *testing.T) {
	got := rotationZ(20).mul(rotationZ(10))
	want := rotationZ(30)
	for i := range want {
		for j := range want[i] {
			checkClose(t, got[i][j], want[i][j], 1e-12)
		}
	}
}

func TestAlcyoneRotationComposition(t *testing.T) {
	v := J2000Direction(56.87115, 24.10514)
	ry, rz := rotationY(30), rotationZ(30)
	for _, tc := range []struct {
		name          string
		first, second rotationMatrix
	}{
		{"Z then Y", rz, ry},
		{"Y then Z", ry, rz},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x1, y1, z1 := tc.first.apply(v.X, v.Y, v.Z)
			wantX, wantY, wantZ := tc.second.apply(x1, y1, z1)

			combined := tc.second.mul(tc.first)
			x, y, z := combined.apply(v.X, v.Y, v.Z)
			checkClose(t, x, wantX, 1e-12)
			checkClose(t, y, wantY, 1e-12)
			checkClose(t, z, wantZ, 1e-12)
			checkClose(t, x*x+y*y+z*z, 1, 1e-12)
			t.Logf("X %.6f  Y %.6f  Z %.6f  Dec %+.6f°", x, y, z, math.Asin(z)/radiansPerDegree)
		})
	}
}

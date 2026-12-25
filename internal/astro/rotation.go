package astro

import "math"

// rotationMatrix stores the rows of a rotation acting on column vectors.
type rotationMatrix [3][3]float64

// rotationZ rotates a vector about +Z. Positive angles turn +X toward +Y.
// To express a fixed vector in axes turned by angleDeg, use -angleDeg.
func rotationZ(angleDeg float64) rotationMatrix {
	s, c := math.Sincos(angleDeg * radiansPerDegree)
	return rotationMatrix{
		{c, -s, 0},
		{s, c, 0},
		{0, 0, 1},
	}
}

// rotationY rotates a vector about +Y. Positive angles turn +Z toward +X
// and +X toward -Z, leaving the Y component unchanged.
func rotationY(angleDeg float64) rotationMatrix {
	s, c := math.Sincos(angleDeg * radiansPerDegree)
	return rotationMatrix{
		{c, 0, s},
		{0, 1, 0},
		{-s, 0, c},
	}
}

// apply takes the dot product of each row with the input vector.
func (m rotationMatrix) apply(x, y, z float64) (rx, ry, rz float64) {
	dot := func(row [3]float64) float64 {
		return row[0]*x + row[1]*y + row[2]*z
	}
	return dot(m[0]), dot(m[1]), dot(m[2])
}

// mul returns m * right. For column vectors, right acts first.
func (m rotationMatrix) mul(right rotationMatrix) rotationMatrix {
	var product rotationMatrix
	// Each column of right is a rotated basis vector. Rotate it again by m.
	for j := range right[0] {
		x, y, z := m.apply(right[0][j], right[1][j], right[2][j])
		product[0][j], product[1][j], product[2][j] = x, y, z
	}
	return product
}

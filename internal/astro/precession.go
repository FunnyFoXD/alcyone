package astro

import (
	"math"
	"time"
)

// MeanCoordinates gives right ascension in [0, 360) and declination in
// [-90, 90] relative to the mean equator and equinox of the observation date.
// At either celestial pole RADefined is false and RADeg should be ignored.
type MeanCoordinates struct {
	RADeg, DeclinationDeg float64
	RADefined             bool
}

// MeanOfDate applies IAU 1976 precession to a fixed J2000 direction for
// the given instant. It reports false for a zero or non-finite
// direction or an instant outside the UTC offset table used by JulianDateTT.
func (v J2000Vector) MeanOfDate(at time.Time) (MeanCoordinates, bool) {
	jdTT, ok := JulianDateTT(at)
	if !ok {
		return MeanCoordinates{}, false
	}
	p := precessionAnglesAt(jdTT)
	x, y, z := p.matrix().apply(v.X, v.Y, v.Z)
	scale := max(math.Abs(x), math.Abs(y), math.Abs(z))
	if scale == 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return MeanCoordinates{}, false
	}

	dec, ra, defined := sphericalAnglesDegrees(x, y, z)
	return MeanCoordinates{RADeg: ra, DeclinationDeg: dec, RADefined: defined}, true
}

// precessionAngles describe the change from the J2000 mean equator and
// equinox to those of a given date in the IAU 1976 model.
type precessionAngles struct {
	zetaDeg  float64
	thetaDeg float64
	zDeg     float64
}

// precessionAnglesAt returns the IAU 1976 angles from J2000 to a Julian date
// in Terrestrial Time (TT). The model is most accurate near J2000.
// https://github.com/liberfa/erfa/blob/master/src/prec76.c
func precessionAnglesAt(jdTT float64) precessionAngles {
	const (
		j2000TT              = 2451545.0
		daysPerJulianCentury = 36525.0
		arcsecondsPerDegree  = 3600.0
	)
	t := (jdTT - j2000TT) / daysPerJulianCentury
	t2 := t * t
	t3 := t2 * t

	// With the starting epoch fixed at J2000, each angle is a cubic in t.
	zetaArcsec := 2306.2181*t + 0.30188*t2 + 0.017998*t3
	thetaArcsec := 2004.3109*t - 0.42665*t2 - 0.041833*t3
	zArcsec := 2306.2181*t + 1.09468*t2 + 0.018203*t3
	return precessionAngles{
		zetaDeg:  zetaArcsec / arcsecondsPerDegree,
		thetaDeg: thetaArcsec / arcsecondsPerDegree,
		zDeg:     zArcsec / arcsecondsPerDegree,
	}
}

// matrix expresses a fixed J2000 direction in the mean frame of date.
// Our rotationY and rotationZ use the opposite angle convention to ERFA.
// https://github.com/liberfa/erfa/blob/master/src/pmat76.c
func (p precessionAngles) matrix() rotationMatrix {
	align := rotationZ(p.zetaDeg)  // Put +Y along the intersection of the equators.
	tilt := rotationY(-p.thetaDeg) // Bring the new north pole to +Z.
	origin := rotationZ(p.zDeg)    // Set zero right ascension at the new equinox.
	return origin.mul(tilt).mul(align)
}

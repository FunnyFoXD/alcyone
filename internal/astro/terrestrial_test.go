package astro

import (
	"testing"
	"time"
)

func TestTAIMinusUTCSeconds(t *testing.T) {
	for _, tc := range []struct {
		at   string
		want int
	}{
		{"1972-01-01T00:00:00Z", 10},
		{"1972-06-30T23:59:59Z", 10},
		{"1972-07-01T00:00:00Z", 11},
		{"2000-01-01T11:58:55.816Z", 32},
		{"2017-01-01T02:59:59.999999999+03:00", 36},
		{"2017-01-01T03:00:00+03:00", 37},
		{"2026-12-24T21:21:00+03:00", 37},
	} {
		at, err := time.Parse(time.RFC3339, tc.at)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := taiMinusUTCSeconds(at); !ok || got != tc.want {
			t.Errorf("%s: got (%d, %t), want (%d, true)", tc.at, got, ok, tc.want)
		}
	}
}

func TestJulianDateTT(t *testing.T) {
	// USNO gives the UTC equivalent of J2000.0 at https://aa.usno.navy.mil/faq/TT.
	j2000 := time.Date(2000, time.January, 1, 11, 58, 55, 816000000, time.UTC)
	jd, ok := JulianDateTT(j2000)
	if !ok {
		t.Fatal("expected a known offset at J2000")
	}
	checkClose(t, jd, 2451545.0, 1e-9)

	msk := time.FixedZone("MSK", 3*3600)
	at := time.Date(2026, time.December, 24, 21, 21, 0, 0, msk)
	for _, instant := range []time.Time{at, at.UTC()} {
		jd, ok := JulianDateTT(instant)
		if !ok {
			t.Fatal("expected a known offset in December 2026")
		}
		// 18:22:09.184 TT, rounded to the precision of a float64 Julian date.
		checkClose(t, jd, 2461399.265384074, 1e-9)
	}
}

func TestJulianDateTTLeapSecond(t *testing.T) {
	// An extra SI second elapsed between these two representable UTC times.
	midnight := time.Date(2017, time.January, 1, 0, 0, 0, 0, time.UTC)
	before, okBefore := JulianDateTT(midnight.Add(-time.Second))
	after, okAfter := JulianDateTT(midnight)
	if !okBefore || !okAfter {
		t.Fatal("expected known offsets on both sides of the leap second")
	}
	checkClose(t, (after-before)*86400, 2, 1e-4)
}

func TestJulianDateTTCoverage(t *testing.T) {
	start := time.Date(1972, time.January, 1, 0, 0, 0, 0, time.UTC)
	for _, at := range []time.Time{start.Add(-time.Nanosecond), taiUTCExpires} {
		if _, ok := JulianDateTT(at); ok {
			t.Errorf("unexpected offset outside the table at %v", at)
		}
	}
	if _, ok := JulianDateTT(taiUTCExpires.Add(-time.Nanosecond)); !ok {
		t.Error("expected a known offset just before expiry")
	}
}

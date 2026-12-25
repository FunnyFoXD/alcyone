package astro

import "time"

// Each TAI − UTC offset takes effect at 00:00 UTC on the first of the month.
// Update the offsets and expiry together from the IERS leap second table.
// https://hpiers.obspm.fr/iers/bul/bulc/Leap_Second.dat (Bulletin C 72)
var taiUTCOffsets = [...]struct {
	year    int
	month   time.Month
	seconds int
}{
	{1972, time.January, 10},
	{1972, time.July, 11},
	{1973, time.January, 12},
	{1974, time.January, 13},
	{1975, time.January, 14},
	{1976, time.January, 15},
	{1977, time.January, 16},
	{1978, time.January, 17},
	{1979, time.January, 18},
	{1980, time.January, 19},
	{1981, time.July, 20},
	{1982, time.July, 21},
	{1983, time.July, 22},
	{1985, time.July, 23},
	{1988, time.January, 24},
	{1990, time.January, 25},
	{1991, time.January, 26},
	{1992, time.July, 27},
	{1993, time.July, 28},
	{1994, time.July, 29},
	{1996, time.January, 30},
	{1997, time.July, 31},
	{1999, time.January, 32},
	{2006, time.January, 33},
	{2009, time.January, 34},
	{2012, time.July, 35},
	{2015, time.July, 36},
	{2017, time.January, 37},
}

var taiUTCExpires = time.Date(2027, time.June, 28, 0, 0, 0, 0, time.UTC)

func taiMinusUTCSeconds(at time.Time) (int, bool) {
	if !at.Before(taiUTCExpires) {
		return 0, false
	}
	year, month, _ := at.UTC().Date()
	// Most observations use the latest offset.
	for i := len(taiUTCOffsets) - 1; i >= 0; i-- {
		entry := taiUTCOffsets[i]
		if year > entry.year || (year == entry.year && month >= entry.month) {
			return entry.seconds, true
		}
	}
	return 0, false
}

// JulianDateTT returns the Julian date in Terrestrial Time for an instant
// in any time zone. It reports false before 1972 or from the table expiry
// onward. Go's time.Time cannot represent the leap second itself (23:59:60).
func JulianDateTT(at time.Time) (jdTT float64, ok bool) {
	const ttMinusTAISeconds = 32.184 // https://aa.usno.navy.mil/faq/TT
	offset, ok := taiMinusUTCSeconds(at)
	if !ok {
		return 0, false
	}
	return JulianDate(at) + (float64(offset)+ttMinusTAISeconds)/86400, true
}

package main

import (
	"bytes"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/FunnyFoXD/alcyone/internal/svg"
)

func mustAlcyone(t *testing.T, at time.Time) svg.Observation {
	t.Helper()
	obs, err := alcyone(at)
	if err != nil {
		t.Fatal(err)
	}
	return obs
}

func TestObservationTime(t *testing.T) {
	for _, tc := range []struct {
		clock, wantUTC string
	}{
		{"12:00", "2026-12-24T09:00:00Z"},
		{"23:59", "2026-12-24T20:59:00Z"},
		{"00:00", "2026-12-24T21:00:00Z"},
		{"02:51", "2026-12-24T23:51:00Z"},
		{"11:59", "2026-12-25T08:59:00Z"},
	} {
		at, err := observationTime(tc.clock)
		if err != nil {
			t.Fatal(err)
		}
		if got := at.UTC().Format(time.RFC3339); got != tc.wantUTC {
			t.Errorf("%s MSK: got %s, want %s", tc.clock, got, tc.wantUTC)
		}
	}
}

func TestAlcyoneSameInstant(t *testing.T) {
	utc := time.Date(2026, time.December, 24, 23, 51, 0, 0, time.UTC)
	local := time.Date(2026, time.December, 25, 2, 51, 0, 0, msk)
	got := mustAlcyone(t, utc)
	if got.Time != local || got.Direction != mustAlcyone(t, local).Direction {
		t.Errorf("expected the same observation in MSK, got %+v", got)
	}
}

func TestAlcyoneOutsideUTCTable(t *testing.T) {
	if _, err := alcyone(time.Unix(0, 0)); err == nil {
		t.Error("expected an error before the start of the UTC offset table")
	}
}

func TestTrackStaysWithObservingNight(t *testing.T) {
	want := mustAlcyone(t, midnight).Track
	if len(want) == 0 || !want[0].Time.Before(midnight) || !want[len(want)-1].Time.After(midnight) {
		t.Fatal("expected a rise-to-set arc spanning midnight")
	}
	for _, clock := range []string{"12:00", "20:21", "21:21", "02:51", "11:59"} {
		at, err := observationTime(clock)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(mustAlcyone(t, at).Track, want) {
			t.Errorf("unexpected change of track at %s", clock)
		}
	}
}

func TestExampleCharts(t *testing.T) {
	for _, tc := range []struct {
		args []string
		file string
	}{
		{nil, "alcyone.svg"},
		{[]string{"-at", "21:21"}, "alcyone-2121.svg"},
		{[]string{"-at", "02:51"}, "alcyone-0251.svg"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			want, err := os.ReadFile(tc.file)
			if err != nil {
				t.Fatal(err)
			}
			var out, diag bytes.Buffer
			if code := run(tc.args, &out, &diag); code != 0 || diag.Len() != 0 {
				t.Fatalf("exit %d: %s", code, diag.String())
			}
			if !bytes.Equal(out.Bytes(), want) {
				t.Fatalf("%s is out of date, regenerate it with the command in the README", tc.file)
			}
		})
	}
}

func TestUsageWritesNoSVG(t *testing.T) {
	for _, tc := range []struct {
		args     []string
		wantCode int
	}{
		{[]string{"-h"}, 0},
		{[]string{"02:51"}, 2},
		{[]string{"-at"}, 2},
		{[]string{"-at", ""}, 2},
		{[]string{"-at", "2:51"}, 2},
		{[]string{"-at", "20:60"}, 2},
		{[]string{"-at", "24:00"}, 2},
		{[]string{"-at", "20:21:00"}, 2},
	} {
		var out, diag bytes.Buffer
		code := run(tc.args, &out, &diag)
		if code != tc.wantCode || out.Len() != 0 || diag.Len() == 0 {
			t.Errorf("args %q: exit %d, stdout %q, stderr %q", tc.args, code, out.String(), diag.String())
		}
	}
}

// Draw Alcyone over Innopolis on the night of 24–25 December 2026.
//
//	go run ./examples/innopolis -at 02:51 > alcyone.svg
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/FunnyFoXD/alcyone/internal/astro"
	"github.com/FunnyFoXD/alcyone/internal/svg"
)

const (
	// Innopolis, in degrees north and east.
	latitude, longitude = 55.74982, 48.74754
	// Alcyone's J2000 right ascension and declination, in degrees.
	raJ2000, decJ2000 = 56.87115, 24.10514
)

var (
	msk      = time.FixedZone("MSK", 3*3600)
	midnight = time.Date(2026, time.December, 25, 0, 0, 0, 0, msk)
)

// observationTime keeps both sides of midnight in the same observing night.
func observationTime(clock string) (time.Time, error) {
	const layout = "15:04"
	t, err := time.Parse(layout, clock)
	if err != nil || len(clock) != len(layout) {
		return time.Time{}, fmt.Errorf("invalid MSK time %q, expected HH:MM", clock)
	}
	day := midnight.Day()
	if t.Hour() >= 12 {
		day--
	}
	return time.Date(midnight.Year(), midnight.Month(), day, t.Hour(), t.Minute(), 0, 0, msk), nil
}

func alcyone(at time.Time) (svg.Observation, error) {
	star := astro.J2000Direction(raJ2000, decJ2000)
	current, ok := star.MeanOfDate(at)
	if !ok || !current.RADefined {
		return svg.Observation{}, fmt.Errorf("cannot determine Alcyone's coordinates at %v", at)
	}
	lst := astro.LocalSiderealDegrees(at, longitude)
	h := astro.HourAngleDegrees(lst, current.RADeg)
	direction := astro.EquatorialDirection(h, current.DeclinationDeg).Horizontal(latitude)

	// Hold the coordinates fixed at local midnight for the whole night's arc.
	night, ok := star.MeanOfDate(midnight)
	if !ok || !night.RADefined {
		return svg.Observation{}, fmt.Errorf("cannot determine Alcyone's coordinates at %v", midnight)
	}
	upper := astro.NearestUpperTransit(midnight, longitude, night.RADeg)
	return svg.Observation{
		Star:      "Alcyone",
		Location:  "Innopolis",
		Time:      at.In(msk),
		Direction: direction,
		Track:     astro.RiseSetTrack(upper, latitude, night.DeclinationDeg),
	}, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("innopolis", flag.ContinueOnError)
	flags.SetOutput(stderr)
	clock := flags.String("at", "20:21", "MSK time (HH:MM) from 24 Dec 2026 12:00 through 25 Dec 11:59")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(stderr, "unexpected argument %q, use -at HH:MM\n", flags.Arg(0))
		return 2
	}

	at, err := observationTime(*clock)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	obs, err := alcyone(at)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := svg.Render(stdout, obs); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

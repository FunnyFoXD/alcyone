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
	// Mean coordinates of Alcyone for December 2026, in degrees.
	ra, declination = 57.27337, 24.18678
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

func alcyone(at time.Time) svg.Observation {
	lst := astro.LocalSiderealDegrees(at, longitude)
	h := astro.HourAngleDegrees(lst, ra)
	direction := astro.EquatorialDirection(h, declination).Horizontal(latitude)
	// Keep the same observing night's track even after the star has set.
	upper := astro.NearestUpperTransit(midnight, longitude, ra)
	return svg.Observation{
		Star:      "Alcyone",
		Location:  "Innopolis",
		Time:      at.In(msk),
		Direction: direction,
		Track:     astro.RiseSetTrack(upper, latitude, declination),
	}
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
	if err := svg.Render(stdout, alcyone(at)); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

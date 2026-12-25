# Alcyone

I'm learning astronomy by building a map of the night sky over Innopolis, Russia.
I started with one star in the Pleiades, Alcyone (η Tauri).

The Go package [`internal/astro`](internal/astro) calculates a star's altitude
and azimuth for a given time and location. I plan to use it for a CLI, an SVG
sky map in this README and a web app.

## One night in Innopolis

At 21:21 on 24 December 2026, Alcyone is almost due south. Five and a half
hours later, it's nearly 35° lower in the sky, just north of west.

| Local time (UTC+3) | Altitude | Azimuth |
| --- | ---: | ---: |
| 24 Dec 20:21 | 56.56° | 154.58° |
| 24 Dec 21:21 | 58.44° | 180.03° |
| 25 Dec 02:51 | 23.80° | 278.50° |

Altitude tells you how high to look above the horizon. Azimuth runs clockwise
from true north, so south is 180° and west is 270°.

## Run the example

You'll need Go 1.27.5 or later. The calculations use only the standard library.
From the repository root, run the [Innopolis test](internal/astro/sidereal_test.go).

```sh
go test -v -run '^TestAlcyoneInnopolis$' ./internal/astro
```

Run all tests with `go test ./...`.

## How the calculation works

The test places the observer at 55.74982° N, 48.74754° E.
[`sidereal.go`](internal/astro/sidereal.go) calculates local sidereal time from
the observation time and longitude. Subtracting Alcyone's right ascension
gives its hour angle.

[`equatorial.go`](internal/astro/equatorial.go) turns the hour angle and
declination into a unit vector pointing at the star.
[`horizontal.go`](internal/astro/horizontal.go) uses the observer's latitude
to express that vector in terms of east, north and up. A star directly
overhead has an altitude of 90° and no azimuth.

The test uses mean coordinates for December 2026. The package doesn't yet
correct J2000 coordinates for precession. It treats UT1 as UTC and ignores
atmospheric refraction and local terrain.

## License

[MIT](LICENSE)

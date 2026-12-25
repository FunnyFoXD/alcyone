# Alcyone

I'm learning astronomy by building a map of the night sky over Innopolis, Russia.
I started with one star in the Pleiades, Alcyone (η Tauri).

The Go package [`internal/astro`](internal/astro) calculates a star's altitude
and azimuth for a given time and location. I use it to draw the charts below
and plan to reuse it in a CLI and a web app.

## One night in Innopolis

At 20:21 on 24 December 2026, Alcyone is high in the southeast. An hour
later, it's almost due south. By 02:51, it's nearly 35° lower in the sky,
just north of west.

Imagine holding each chart overhead with north at the top. East is on
your left. The center is directly above you, and the rim is the horizon.

| MSK (UTC+3) | 24 Dec 20:21 | 24 Dec 21:21 | 25 Dec 02:51 |
| --- | :---: | :---: | :---: |
| Sky chart | ![Alcyone in the southeast](examples/innopolis/alcyone.svg) | ![Alcyone almost due south](examples/innopolis/alcyone-2121.svg) | ![Alcyone just north of west](examples/innopolis/alcyone-0251.svg) |
| Altitude | 56.56° | 58.44° | 23.80° |
| Azimuth | 154.58° | 180.03° | 278.50° |

Altitude tells you how high to look above the horizon. Azimuth starts at
true north (0°) and increases toward east (90°), south (180°) and west
(270°). On these overhead charts, that order runs counterclockwise.

## Run the example

You'll need Go 1.27.5 or later. The [example](examples/innopolis/main.go)
uses only the standard library and writes SVG to standard output.

Set the local time with `-at HH:MM` (MSK, UTC+3). The default is `20:21`. To keep
the whole night together, the example treats times from 12:00 to 23:59
as 24 December 2026 and times from 00:00 to 11:59 as 25 December.

To redraw all three charts, run these commands from the repository root.

```sh
go run ./examples/innopolis > examples/innopolis/alcyone.svg
go run ./examples/innopolis -at 21:21 > examples/innopolis/alcyone-2121.svg
go run ./examples/innopolis -at 02:51 > examples/innopolis/alcyone-0251.svg
```

The [Innopolis test](internal/astro/sidereal_test.go) prints the calculations
for all three times.

```sh
go test -v -run '^TestAlcyoneInnopolis$' ./internal/astro
```

Run all tests with `go test ./...`.

## How the calculation works

The observer is at 55.74982° N, 48.74754° E.
[`sidereal.go`](internal/astro/sidereal.go) calculates local sidereal time from
the observation time and longitude. Subtracting Alcyone's right ascension
gives its hour angle.

[`equatorial.go`](internal/astro/equatorial.go) turns the hour angle and
declination into a unit vector pointing at the star.
[`horizontal.go`](internal/astro/horizontal.go) uses the observer's latitude
to express that vector in terms of east, north and up. A star directly
overhead has an altitude of 90° and no azimuth.

[`internal/projection`](internal/projection) maps the direction onto a disk.
A star 45° above the horizon falls halfway between the center and the rim.
[`internal/svg`](internal/svg) draws the chart on a 600 × 600 canvas.

The example uses mean coordinates for December 2026. The package doesn't yet
correct J2000 coordinates for precession. It treats UT1 as UTC and ignores
atmospheric refraction and local terrain.

## License

[MIT](LICENSE)

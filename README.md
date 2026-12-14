# mab-go/nmea

<p align="center">
  <a href="https://github.com/mab-go/nmea/actions"><img src="https://img.shields.io/github/check-runs/mab-go/nmea/main?style=flat&labelColor=555555&label=checks" alt="Build Status" /></a>
  <a href="https://codecov.io/gh/mab-go/nmea"><img src="https://img.shields.io/codecov/c/github/mab-go/nmea?style=flat&logo=codecov&logoColor=white&labelColor=555555" alt="Code Coverage" /></a>
  <a href="https://goreportcard.com/report/github.com/mab-go/nmea"><img src="https://goreportcard.com/badge/github.com/mab-go/nmea?style=flat" alt="Go Report Card" /></a>
  <a href="https://pkg.go.dev/github.com/mab-go/nmea"><img src="https://img.shields.io/badge/-reference-00ADD8?style=flat&logo=go&logoColor=white&labelColor=555555" alt="Go Reference" /></a>
  <a href="https://deepwiki.com/mab-go/nmea"><img src="https://img.shields.io/badge/DeepWiki-nmea-blue?style=flat&logoColor=white&labelColor=555555" alt="Ask DeepWiki" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/mab-go/nmea?style=flat&labelColor=555555" alt="License: MIT" /></a>
</p>

A Go library for parsing NMEA 0183 sentences. It verifies checksums and
decodes the six sentences a GNSS receiver sends by default (GGA, GLL, GSA,
GSV, RMC and VTG) from any talker (`$GPGGA`, `$GNGGA`, …) into typed Go
values, with positions in signed decimal degrees.

---

## Quick Start

```go
import (
    "errors"
    "fmt"

    "github.com/mab-go/nmea"
    "github.com/mab-go/nmea/sentence"
    "github.com/mab-go/nmea/sentence/gga"
    "github.com/mab-go/nmea/sentence/gsa"
)

s, err := nmea.Parse("$GNGGA,092725.00,4717.11399,N,00833.91590,E,1,08,1.01,499.6,M,48.0,M,,*45")
switch v := s.(type) {
case *gga.GGA:
    fmt.Printf("%.5f, %.5f, %v satellites\n", v.Latitude.V, v.Longitude.V, v.SatCount)
case *gsa.GSA:
    fmt.Printf("%v fix, HDOP %v\n", v.FixMode, v.HDOP)
default:
    if errors.Is(err, sentence.ErrUnsupportedType) {
        // A valid sentence of a type this module does not parse: skip it.
    }
}
```

Each sentence package also has its own `Parse` (e.g. `gga.Parse`) for when
you know the type in advance.

---

## Installation

```bash
go get github.com/mab-go/nmea
```

Requires Go 1.22 or later. The module has no dependencies.

---

## Supported Sentences

| Package        | Sentence | Description                                                                      |
|----------------|----------|----------------------------------------------------------------------------------|
| `sentence/gga` | GGA      | Fix data: time, position, fix quality, satellite count, HDOP, altitude, DGPS     |
| `sentence/gll` | GLL      | Geographic position: position, fix time, data status, mode                       |
| `sentence/gsa` | GSA      | DOP and active satellites: selection mode, fix mode, satellite IDs, PDOP/HDOP/VDOP |
| `sentence/gsv` | GSV      | Satellites in view: ID, elevation, azimuth and SNR of up to 4 satellites per sentence |
| `sentence/rmc` | RMC      | Recommended minimum data: time, date, position, speed, course, magnetic variation |
| `sentence/vtg` | VTG      | Course and speed over ground: true and magnetic course, speed in knots and km/h   |

Every package accepts any talker ID and records it in the `Talker` field.

### Field values

- Fields a receiver may leave empty (e.g. the position before it has a fix)
  are `sentence.Optional[T]`: `Valid` is false when the field was empty, so an
  absent value is never confused with a real zero. `Optional` marshals to JSON
  `null` when absent.
- Latitude and longitude are decimal degrees, negative for south and west.
- Times are `sentence.NMEATime` (UTC hour/minute/second/millisecond, without
  float precision loss); enums use their zero value for an empty field.
- Values are range-checked (e.g. latitude at most 90°, DOP at least 0).

### Errors

Every `Parse` function returns errors you can inspect with `errors.Is` and
`errors.As`, so a stream reader can decide what to do with each bad line:

```go
s, err := nmea.Parse(line) // a trailing "\r\n" is fine
switch {
case errors.Is(err, sentence.ErrMalformedSentence), errors.Is(err, sentence.ErrChecksumMismatch):
    // Not a valid NMEA sentence (noise, truncation, corruption): skip it.
case errors.Is(err, sentence.ErrUnsupportedType):
    // A valid sentence of a type this module does not parse.
case err != nil:
    var pe *sentence.ParsingError
    errors.As(err, &pe) // pe.Segment is the index of the offending field
}
```

A sentence package's own `Parse` returns a `*sentence.ParsingError` wrapping
`sentence.ErrUnexpectedType` when given a sentence of another type.

---

## Development

First-time setup (installs golangci-lint, goimports, gocyclo into `./bin`):

```bash
make setup
```

Then:

```bash
make test         # Run all tests (with -race by default)
make test:cover   # Tests + HTML coverage report
make cover:check  # Fail if any package is below 95% coverage (generated code excluded)
make fuzz         # Run every fuzz target (FUZZTIME=30s each by default)
make lint         # golangci-lint
make vuln         # govulncheck
make fmt          # goimports
```

Run `make help` for the full list of targets.

---

## License

MIT. See [LICENSE](LICENSE).

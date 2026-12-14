# mab-go/nmea

<p align="center">
  <a href="https://github.com/mab-go/nmea/actions"><img src="https://img.shields.io/github/check-runs/mab-go/nmea/main?style=flat&labelColor=555555&label=checks" alt="Build Status" /></a>
  <a href="https://codecov.io/gh/mab-go/nmea"><img src="https://img.shields.io/codecov/c/github/mab-go/nmea?style=flat&logo=codecov&logoColor=white&labelColor=555555" alt="Code Coverage" /></a>
  <a href="https://goreportcard.com/report/github.com/mab-go/nmea"><img src="https://goreportcard.com/badge/github.com/mab-go/nmea?style=flat" alt="Go Report Card" /></a>
  <a href="https://pkg.go.dev/github.com/mab-go/nmea"><img src="https://img.shields.io/badge/-reference-00ADD8?style=flat&logo=go&logoColor=white&labelColor=555555" alt="Go Reference" /></a>
  <a href="https://deepwiki.com/mab-go/nmea"><img src="https://img.shields.io/badge/DeepWiki-nmea-blue?style=flat&logoColor=white&labelColor=555555" alt="Ask DeepWiki" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/mab-go/nmea?style=flat&labelColor=555555" alt="License: MIT" /></a>
</p>

A Go library for parsing NMEA 0183 sentences. Verify checksums, extract typed
fields, and decode sentence types like GPGGA and GPGLL into structured Go
values.

---

## Quick Start

```go
import (
    "fmt"
    "log"

    "github.com/mab-go/nmea/sentence/gpgga"
)

fix, err := gpgga.Parse("$GPGGA,174800.864,4002.741,N,07618.550,W,1,12,1.0,0.0,M,0.0,M,,*70")
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Lat: %f %s, Lon: %f %s\n", fix.Latitude, fix.NorthSouth, fix.Longitude, fix.EastWest)
```

---

## Installation

```bash
go get github.com/mab-go/nmea
```

Requires Go 1.22 or later. The module has no dependencies.

---

## Supported Sentences

| Package          | Sentence | Description                                                                          |
|------------------|----------|--------------------------------------------------------------------------------------|
| `sentence/gpgga` | GPGGA    | GPS fix data: time, lat/lon, fix quality, satellite count, HDOP, altitude            |
| `sentence/gpgll` | GPGLL    | Geographic position: lat/lon, fix time, data status, mode                            |
| `sentence/gpgsa` | GPGSA    | GPS DOP and active satellites: selection mode, fix mode, PRN list, PDOP/HDOP/VDOP    |
| `sentence/gpvtg` | GPVTG    | Track made good and ground speed: true/magnetic track, speed in knots and km/h, mode |

The `sentence` package provides lower-level building blocks usable with any
NMEA 0183 sentence:

- **`VerifyChecksum`** — validates the `*XX` checksum on a raw sentence string
- **`SegmentParser`** — splits a sentence into typed fields (`AsFloat64`,
  `AsInt16`, `AsString`, `AsNMEATime`, and more)
- **`NMEATime`** — UTC fix time as hour/minute/second/millisecond (no float
  precision loss)

### Errors

Every `Parse` function returns errors you can inspect with `errors.Is` and
`errors.As`, so a stream reader can decide what to do with each bad line:

```go
fix, err := gpgga.Parse(line) // a trailing "\r\n" is fine
switch {
case errors.Is(err, sentence.ErrMalformedSentence), errors.Is(err, sentence.ErrChecksumMismatch):
    // Not a valid NMEA sentence (noise, truncation, corruption): skip it.
case errors.Is(err, sentence.ErrUnexpectedType):
    // A valid sentence of some other type: route it elsewhere.
case err != nil:
    var pe *sentence.ParsingError
    errors.As(err, &pe) // pe.Segment is the index of the offending field
}
```

Fields a receiver leaves empty (e.g. position before it has a fix) parse as
zero values rather than errors.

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

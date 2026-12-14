# mab-go/nmea

<p align="center">
  <a href="https://github.com/mab-go/nmea/actions"><img src="https://img.shields.io/github/check-runs/mab-go/nmea/main?style=flat&labelColor=555555&label=checks" alt="Build Status" /></a>
  <a href="https://codecov.io/gh/mab-go/nmea"><img src="https://img.shields.io/codecov/c/github/mab-go/nmea?style=flat&logo=codecov&logoColor=white&labelColor=555555" alt="Code Coverage" /></a>
  <a href="https://goreportcard.com/report/github.com/mab-go/nmea"><img src="https://goreportcard.com/badge/github.com/mab-go/nmea?style=flat" alt="Go Report Card" /></a>
  <a href="https://pkg.go.dev/github.com/mab-go/nmea"><img src="https://img.shields.io/badge/-reference-00ADD8?style=flat&logo=go&logoColor=white&labelColor=555555" alt="Go Reference" /></a>
  <a href="https://deepwiki.com/mab-go/nmea"><img src="https://img.shields.io/badge/DeepWiki-nmea-blue?style=flat&logoColor=white&labelColor=555555" alt="Ask DeepWiki" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/mab-go/nmea?style=flat&labelColor=555555" alt="License: MIT" /></a>
</p>

A Go library for parsing NMEA 0183 sentences: the text protocol that GPS and other GNSS receivers
use to report position, time and satellite data. It verifies each sentence's checksum and decodes
the six sentences a receiver sends by default (GGA, GLL, GSA, GSV, RMC and VTG) from any talker
into typed Go values.

**Status: feature-complete and frozen at v1.0.0.** The API will not change and no new sentence
types will be added. For other sentences (AIS, proprietary, …), use
[github.com/adrianmo/go-nmea](https://github.com/adrianmo/go-nmea).

---

## Installation

```bash
go get github.com/mab-go/nmea
```

Requires Go 1.22 or later. The module has no dependencies.

---

## Quick Start

```go
package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/mab-go/nmea"
	"github.com/mab-go/nmea/sentence"
	"github.com/mab-go/nmea/sentence/gga"
	"github.com/mab-go/nmea/sentence/gsv"
	"github.com/mab-go/nmea/sentence/rmc"
)

func main() {
	lines := []string{
		"$GNRMC,091232.000,A,4813.0535,N,00824.8697,E,0.00,0.00,101015,,,A,V*06",
		"$GNGGA,092725.00,4717.11399,N,00833.91590,E,1,08,1.01,499.6,M,48.0,M,,*45",
		"$GBGSV,1,1,04,09,22,048,13,20,15,298,09,25,43,063,08,32,69,319,11,B*02",
		"$GPTXT,01,01,02,ANTSTATUS=OK*3B",
		"$GNGLL,4717.11364,N,00833.91565,E,092321.00,A,A*00",
	}

	for _, line := range lines {
		s, err := nmea.Parse(line) // a trailing "\r\n" is fine

		switch v := s.(type) {
		case *rmc.RMC:
			when := v.Date.V.Time(v.FixTime.V)
			fmt.Printf("%s RMC: %.6f, %.6f at %s, %v knots\n", v.Talker, v.Latitude.V, v.Longitude.V,
				when.Format(time.RFC3339), v.SpeedKnots)
		case *gga.GGA:
			fmt.Printf("%s GGA: fix quality %v, %v satellites, altitude %v m\n", v.Talker, v.FixQuality, v.SatCount,
				v.Altitude)
		case *gsv.GSV:
			fmt.Printf("%s GSV: %d of %d satellites in view, signal ID %v\n", v.Talker, len(v.Satellites),
				v.SatellitesInView, v.SignalID)
		default:
			switch {
			case errors.Is(err, sentence.ErrUnsupportedType):
				fmt.Println("skipped:", err)
			case err != nil:
				fmt.Println("rejected:", err)
			}
		}
	}
}
```

This prints:

```
GN RMC: 48.217558, 8.414495 at 2015-10-10T09:12:32Z, 0 knots
GN GGA: fix quality 1, 8 satellites, altitude 499.6 m
GB GSV: 4 of 4 satellites in view, signal ID 11
skipped: unsupported sentence type: "GPTXT"
rejected: checksum mismatch: calculated checksum value "7E" does not match sentence-specified value of "00"
```

It is the package's `ExampleParse`, which `go test` runs. Each sentence package also has its own
`Parse` (e.g. `rmc.Parse`) for when you know the type in advance.

---

## Supported Sentences

| Package        | Sentence | Contents                                                                              |
|----------------|----------|---------------------------------------------------------------------------------------|
| `sentence/gga` | GGA      | Fix data: time, position, fix quality, satellites used, HDOP, altitude, geoid height, DGPS |
| `sentence/gll` | GLL      | Geographic position: position, time, data status, mode                                |
| `sentence/gsa` | GSA      | DOP and active satellites: selection mode, fix mode, satellite IDs, PDOP/HDOP/VDOP, system ID |
| `sentence/gsv` | GSV      | Satellites in view: ID, elevation, azimuth and SNR of up to 4 satellites, signal ID   |
| `sentence/rmc` | RMC      | Recommended minimum data: time, date, status, position, speed, course, magnetic variation, mode |
| `sentence/vtg` | VTG      | Course and speed over ground: true and magnetic course, speed in knots and km/h, mode |

- **Talkers:** every package accepts any two-letter talker ID (`GP` GPS, `GN` multi-GNSS, `GL`
  GLONASS, `GA` Galileo, `GB`/`BD` BeiDou, `GQ` QZSS, …) and records it in the `Talker` field.
  Proprietary sentences (`$P…`) are not parsed.
- **NMEA versions:** sentences from NMEA 2.0 to 4.11 parse, as does the NMEA 1.5 GLL form without
  time and status (but not the NMEA 1.x VTG form; see Known Limitations). Fields that later
  versions added (mode indicators, RMC navigational status, GSA system ID, GSV signal ID) are read
  when present and are absent otherwise; extra trailing fields are ignored (except in GSV, where
  they are ambiguous, and in the 30-element GSA form with 24 satellite slots).
- **Receiver quirks:** forms that real receivers send outside the standard are accepted where
  their meaning is unambiguous, and documented on the fields they affect: RMC magnetic variation
  sent as `999.9` (not available), as a direction without a value, or as a single element before
  the mode; GGA without its last element; GSA with 24 satellite slots, or a decimal number where
  NMEA 4.10 puts the system ID; a GSV satellite block without an ID (skipped); and 60 minutes in a
  coordinate (`8960.0000,N` is 90° N).
- **Tested on real data:** 31 receiver logs from the [GPSD](https://gpsd.io) project (u-blox,
  Quectel, Unicore, SkyTraq, ST, Garmin, SiRF, MTK, Magellan, Motorola and others, 2005 to 2026),
  and cross-checked field by field against go-nmea. See `testdata/corpus` and `tools/crosscheck`.

---

## Field Values

- **Absent is not zero.** A field a receiver may leave empty (the position before a fix, an
  unknown altitude, …) is a `sentence.Optional[T]`: `Valid` is false when the field was empty, so an
  absent value is never confused with a real `0`. `Optional` prints as `""` and marshals to JSON
  `null` when absent. Counters that NMEA never leaves empty (GSV's message numbers) are plain
  `int`s.
- **Positions** are decimal degrees, negative for south and west. RMC's magnetic variation is
  likewise negative for west.
- **Units** are fixed and named in each field: speeds in knots (VTG also km/h), altitudes in
  meters, angles in degrees, SNR in dB-Hz. Unit letters in the sentence are checked, not exposed.
- **Times and dates** are `sentence.NMEATime` (UTC, with milliseconds) and `sentence.NMEADate`
  (with the two-digit year as sent). `date.Time(t)` combines them into a `time.Time`, reading years
  80 to 99 as 1980 to 1999 and 00 to 79 as 2000 to 2079.
- **Enums** (fix quality, data status, mode, …) are named constants whose `String()` is the letter
  or digit NMEA uses; the zero value means the field was empty, and prints and marshals as `""`.
- **Validation:** every value with a natural range is checked (latitude at most 90°, at most 60
  minutes, course 0 to 360, DOP at least 0, elevation 0 to 90, …), as are dates, unit letters and
  enum letters. Numbers must be plain decimals; coordinates need at least two digits of degrees
  for latitude and three for longitude (so decimal degrees are not misread as minutes), and times
  at least five digits (`hmmss`). Matching is case-insensitive.

---

## Errors

Every error falls into exactly one category, so a stream reader can decide what to do with each
line:

| Category    | Test                                                      | Meaning |
|-------------|-----------------------------------------------------------|---------|
| malformed   | `errors.Is(err, sentence.ErrMalformedSentence)`           | Not an NMEA sentence: no `$` or `!`, no checksum, no address field, bad characters, junk after the checksum, two sentences run together |
| checksum    | `errors.Is(err, sentence.ErrChecksumMismatch)`            | Corrupted in transit |
| unsupported | `errors.Is(err, sentence.ErrUnsupportedType)`             | A valid sentence of a type this module does not parse, including proprietary (`$P…`) and encapsulation (`!…`, e.g. AIS) sentences (`nmea.Parse` only) |
| wrong type  | `errors.Is(err, sentence.ErrUnexpectedType)`              | A sentence package's `Parse` was given another type, or an encapsulation (`!…`) sentence |
| field       | `errors.As(err, &pe)` with `pe *sentence.ParsingError`    | A field is missing, malformed or out of range: `pe.Segment` is its index, and `pe.Err` the cause, if any |

The wrong-type error is also a `*sentence.ParsingError`, for segment 0. Trailing `\r` and `\n`
characters are not an error.

---

## Known Limitations

- **Six sentence types.** Everything else, including AIS (`!AIVDM`) and proprietary (`$P…`, such
  as Quectel's `$PQGSV`) sentences, is reported as unsupported; NMEA 4 tag blocks (`\s:…\`) are
  malformed.
- **GSV is parsed one sentence at a time.** Combining a group of GSV sentences, and checking the
  satellites-in-view count against them, is up to the caller (see `gsv.ExampleParse`).
- **Placeholder values are errors.** Some receivers send impossible values before they have a fix
  (a SiRF II chipset sends the position `36000.0000,N,72000.0000,E`); these are field errors rather
  than absent values.
- **Rejected receiver quirks.** Sentences without a checksum (the HP 58534A sends none) are
  malformed. The Magellan eXplorist 110 swaps the status and mode of GLL while it has no fix, and
  the i.Trek M3 truncates its no-fix GSA; both are field errors. Values that gpsd documents but
  that no log in the test corpus contains are rejected too: GSA fix mode `E` (u-blox Antaris dead
  reckoning) and the Quectel mode letters `C`, `U` and `V`.
- **Two-digit years** are kept as sent; `NMEADate.Time` cannot correct the old dates (e.g. 1999)
  that receivers with a GPS week-rollover bug report.
- **Legacy forms:** the NMEA 1.x VTG form without unit letters is rejected.
- **Deliberately lenient:** the 82-character sentence limit is not enforced, talker IDs, enum
  letters and units match case-insensitively, and any trailing `\r` and `\n` characters are
  ignored.

---

## Development

First-time setup (installs golangci-lint, goimports, gocyclo and govulncheck into `./bin`):

```bash
make setup
```

Then:

```bash
make test         # Run all tests (with -race by default)
make test:cover   # Tests + HTML coverage report
make cover:check  # Fail if any package is below 95% coverage
make fuzz         # Run every fuzz target (FUZZTIME=30s each by default)
make crosscheck   # Compare every field with go-nmea over the test corpus
make lint         # golangci-lint (both modules)
make vuln         # govulncheck
make fmt          # goimports
```

Run `make help` for the full list of targets.

---

## License

MIT. See [LICENSE](LICENSE).

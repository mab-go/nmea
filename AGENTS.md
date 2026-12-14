# AGENTS.md — mab-go/nmea

This file is the authoritative briefing for any AI agent working on this project. Read it in full before writing any code or making any changes.

---

## Status: frozen at v1.0.0

The module is feature-complete: six sentence types (GGA, GLL, GSA, GSV, RMC, VTG), a stable API,
and no planned releases after v1.0.0 (the repository is to be archived). Any later change must keep
the v1 API and the error contract exactly; adding sentence types or exported identifiers is out of
scope. The sections below document how the library was built and how to verify a change.

---

## Project Summary

`mab-go/nmea` is a Go library for parsing NMEA 0183 sentences from GPS and navigation data streams. The module path is `github.com/mab-go/nmea` and the project lives at `/home/matt/Projects/mab-go/nmea`.

Each sentence type is implemented as its own sub-package under `sentence/`, named by its sentence
formatter (`gga`, not `gpgga`) and accepting any talker (`$GPGGA`, `$GNGGA`, …). `nmea.Parse`
dispatches a sentence of any supported type to its package. Adding a sentence type is the primary
extension workflow — follow the patterns in `sentence/gga/` exactly.

---

## Project Structure

```
nmea.go                    — nmea.Parse: dispatches to the sentence packages
nmea_test.go               — dispatcher tests and ExampleParse (the README Quick Start)
readme_test.go             — TestReadme: the README Quick Start must equal ExampleParse
corpus_test.go             — TestCorpus: every line of testdata/corpus must parse (or be an expected failure)
testdata/corpus/
  README.md                — provenance and license of every log
  expected-failures.txt    — "file:line category reason" for corpus lines that must fail
  gpsd/*.log               — real receiver logs from the GPSD project (BSD-2-Clause); emails removed
internal/
  enum/                    — String, MarshalText, UnmarshalText for the enum types (from a names table)
  segment/                 — segment.Parser: splits a sentence and reads typed fields (not public)
    segment.go             — Parse, Address, Optional*/Required*, OptionalHexDigit, Measure, Latitude/Longitude, Signed, Enum, Fail
    time.go                — parseNMEATime, parseNMEADate
    segment_test.go / time_test.go
  nmeatest/                — test helpers: WithChecksum, Some, Classify, IsTalker, Check*, AssertCoordinate
sentence/
  sentence.go              — package doc, NMEASentence interface
  errors.go                — the error contract: sentinels and ParsingError
  checksum.go              — VerifyChecksum
  optional.go              — Optional[T]: a value that may be absent
  nmeatime.go / nmeadate.go — NMEATime, NMEADate (and NMEADate.Time)
  enum.go                  — shared enums: DataStatus, Mode
  fixtures_test.go         — inline real-device fixtures for the checksum tests
  *_test.go
  gga/                     — Global Positioning System Fix Data
    gga.go                 — GGA struct, TalkerID(), SentenceType(), Parse()
    enum.go                — FixQuality
    gga_test.go            — inline test vectors, error tests, FuzzParse, ExampleParse
  gll/                     — Geographic Position (uses the shared enums only)
    gll.go / gll_test.go
  gsa/                     — GNSS DOP and Active Satellites
    gsa.go / enum.go (SelectionMode, FixMode) / gsa_test.go
  gsv/                     — GNSS Satellites in View (one sentence of a group; no enums)
    gsv.go / gsv_test.go
  rmc/                     — Recommended Minimum Specific GNSS Data
    rmc.go / enum.go (NavStatus) / rmc_test.go
  vtg/                     — Course Over Ground and Ground Speed (uses the shared Mode only)
    vtg.go / vtg_test.go
tools/
  cover-check.sh           — per-package coverage floor (make cover:check)
  crosscheck/              — nested module: compares results with adrianmo/go-nmea over the corpus
    main.go / explain.go   — comparers per sentence type; explain() maps differences to rules
    KNOWN_DIFFERENCES.md   — every accepted difference from go-nmea, with its rule ID
.agents/
  skills/                  — agent skills (symlinked from .claude/skills)
.claude/
  skills/                  — symlink → ../.agents/skills/
CHANGELOG.md               — v1.0.0 release notes, including the breaking changes from pre-1.0 main
Makefile                   — build, test, lint, fmt, fuzz, crosscheck targets
.golangci.yaml             — golangci-lint v2 config
CLAUDE.md                  — symlink → AGENTS.md
```

---

## Adding a New Sentence Type

Create `sentence/<type>/` (lower case, e.g. `rmc`) with `<type>.go` and `<type>_test.go`, plus
`enum.go` if the sentence has enums of its own. Then:

- register it in `nmea.go` (`parsers` map and the `Parse` doc comment) and in `nmea_test.go`
  (`direct` and `dispatchTestData`);
- add it to `corpusTypes` in `corpus_test.go`, and make every corpus line of the type parse (or
  list it, with a reason, in `testdata/corpus/expected-failures.txt`);
- add a comparer for it to `tools/crosscheck/main.go`, and fix or explain (in `explain.go` and
  `KNOWN_DIFFERENCES.md`) every difference `make crosscheck` reports;
- update the Project Structure tree and the README.

### `<type>.go`

```go
// Package <type> parses <TYPE> (<Full Name>) sentences, which report …, from any talker (e.g.
// "$GP<TYPE>" or "$GN<TYPE>").
package <type> // import "github.com/mab-go/nmea/sentence/<type>"

import (
    "math"

    "github.com/mab-go/nmea/internal/segment"
    "github.com/mab-go/nmea/sentence"
)

// <TYPE> represents a <TYPE> (<Full Name>) sentence.
//
// <Which elements are required, what a no-fix sentence looks like, which fields are ignored.>
type <TYPE> struct {
    // Talker is the talker ID from element [0] in upper case, e.g. "GP" (GPS) or "GN" (GNSS).
    Talker string

    // Each field comment gives its element index, unit, range, what absence means, and (for
    // trailing fields) the NMEA version that added it, e.g.:
    // Speed is the speed over ground in knots (at least 0). It is element [7].
    Speed sentence.Optional[float64]
    // ...
}

// TalkerID returns x.Talker, the talker ID of the sentence (e.g. "GP").
func (x <TYPE>) TalkerID() string { return x.Talker }

// SentenceType returns "<TYPE>".
func (<TYPE>) SentenceType() string { return "<TYPE>" }

// Ensure that <TYPE> implements the NMEASentence interface.
var _ sentence.NMEASentence = <TYPE>{}

// Parse parses a <TYPE> sentence from any talker. A trailing line terminator is ignored. See the
// sentence package for the errors it returns.
func Parse(s string) (*<TYPE>, error) {
    var p segment.Parser
    if err := p.Parse(s); err != nil {
        return nil, err
    }

    result := &<TYPE>{
        Talker:   p.Address("<TYPE>"),
        Latitude: p.Latitude(3, 4),
        Speed:    p.OptionalFloat(7, 0, math.Inf(1)),
        Altitude: p.Measure(9, 10, "M", math.Inf(-1), math.Inf(1)), // value + fixed unit letter
        Status:   segment.Enum[sentence.DataStatus](&p, 2, "a DataStatus"),
        // ...
    }

    if p.SegmentCount() > 12 { // a trailing field added in a later NMEA version
        result.Mode = segment.Enum[sentence.Mode](&p, 12, "a Mode")
    }

    if err := p.Err(); err != nil {
        return nil, err
    }

    return result, nil
}
```

There is no `parser.go`: enums are read with the generic `segment.Enum` directly.

### `enum.go` (only for enums specific to this sentence)

Use the shared `sentence.DataStatus` and `sentence.Mode` wherever the sentence has a status (A/V)
or mode indicator field; do not copy them into the package.

```go
package <type>

import "github.com/mab-go/nmea/internal/enum"

// MyEnum indicates … (element [n] of a <TYPE> sentence). The zero value means the field was empty.
type MyEnum int

const (
    // ValueAMyEnum indicates …. Its NMEA text is "A".
    ValueAMyEnum MyEnum = iota + 1

    // ValueBMyEnum indicates …. Its NMEA text is "B".
    ValueBMyEnum
)

// myEnumNames is the NMEA text of each MyEnum, indexed by value.
var myEnumNames = []string{"", "A", "B"}

// String returns the NMEA text of m ("A" or "B"), or "" for the zero value.
func (m MyEnum) String() string {
    return enum.String(m, myEnumNames, "MyEnum")
}

// MarshalText returns the NMEA text of m, or "" for the zero value. It returns an error if m
// is not a MyEnum.
func (m MyEnum) MarshalText() ([]byte, error) {
    return enum.MarshalText(m, myEnumNames, "MyEnum")
}

// UnmarshalText sets m to the MyEnum whose NMEA text is text (in either case), or to the zero
// value if text is empty. It returns an error, and leaves m unchanged, if text is not the text of
// a MyEnum.
func (m *MyEnum) UnmarshalText(text []byte) error {
    v, err := enum.UnmarshalText[MyEnum](text, myEnumNames, "MyEnum")
    if err != nil {
        return err
    }

    *m = v

    return nil
}
```

Read it in `Parse` with `segment.Enum[MyEnum](&p, n, "a MyEnum")`, which uses `UnmarshalText`.

### `<type>_test.go`

All test data is inline Go; the module has no dependencies, test-only or otherwise. Follow
`gga/gga_test.go`, and use `internal/nmeatest` (`WithChecksum` to build sentences — never compute a
checksum by hand — `Some`, `Classify`, `AssertCoordinate`, `CheckRange`/`CheckTime`/`CheckDate`):

- `goodTestData` — title → `testVec{input, expected}`. Covers: ≥3 real-device sentences from ≥2
  receivers, each with a `// Source:` provenance comment; ≥2 talkers; the no-fix form (empty
  fields); every NMEA-version variant (missing and extra trailing fields); literal zeros (present,
  not absent); every range bound; a lower-case checksum. Compare coordinates with
  `nmeatest.AssertCoordinate`.
- `badTestData` — title → `badVec{input, segment, errMsg}`: a syntax error for every field, every
  range bound, coordinate value/hemisphere pairing, wrong unit letters, too few segments. Build them
  from a valid `baseBody` with a `withField(i, v)` helper.
- `TestParse_goodData`; `TestParse_badData` (asserts the exact message, the `Segment`, and the
  `nmeatest.Classify` category); `TestParse_errorKinds` (malformed, checksum, wrong type);
  `TestParse_lineTerminators`; `TestParse_firstErrorWins`; `Test<TYPE>_NMEASentence`.
- `FuzzParse`, seeded with every vector: on error the result is nil and `nmeatest.Classify`
  accepts the error; on success every documented invariant holds (`checkInvariants`) and a second
  parse gives an equal result.
- `ExampleParse` with an `// Output:` comment.

---

## Field Types

1. Numbers, times and dates that a receiver may leave empty are `sentence.Optional[T]`: an empty
   segment gives `Valid == false`; a literal `0` gives `Valid == true, V == 0`.
2. Values the standard never leaves empty are plain types (`RequiredInt`); empty is an error.
3. Enums use `iota + 1`; their zero value means the field was empty.
4. Unit and indicator letters (`M`, `T`, `N`, `K`, …) are validated as the expected letter or
   empty (`Measure`) and are not exposed.
5. Only `int` and `float64`; no sized integer types.
6. Coordinates are `Optional[float64]` in signed decimal degrees (south and west negative), read
   with `Latitude`/`Longitude`: value and hemisphere both empty means absent, exactly one empty is
   an error; latitude needs at least 2 digits of degrees and longitude 3 (so decimal degrees are
   not read as minutes); minutes are at most 60 (exactly 60 occurs: rounding, MTK's `8960.0000`);
   latitude is at most 90° and longitude at most 180°. Other signed angles (e.g. magnetic
   variation) use `Signed`, which reads an empty value as absent whatever the direction.
7. Every value with a natural range is range-checked (`OptionalFloat(i, lo, hi)` etc.; use
   `math.Inf` or `math.MinInt`/`math.MaxInt` for an open bound). If real receivers legitimately
   exceed a rule, widen it and document that on the field; never accept syntactic garbage.
8. Trailing fields added in later NMEA versions are read only when `SegmentCount()` shows they are
   present; extra trailing segments are ignored (except in GSV, where they are ambiguous, and in
   the 30-element GSA form with 24 PRN slots).

---

## Error Contract

Every error a `Parse` function returns falls into exactly one category (`nmeatest.Classify`
checks this). Callers rely on these, so keep them stable:

| Category | Condition | Error |
|---|---|---|
| malformed | Not framed as `$…*hh` (or `!…*hh`), no address field, bad bytes, junk after the checksum | wraps `sentence.ErrMalformedSentence` |
| checksum | Checksum mismatch | wraps `sentence.ErrChecksumMismatch` |
| unsupported | (`nmea.Parse` only) a valid sentence of a type this module does not parse, a proprietary `$P…` sentence, or an encapsulation `!…` sentence | wraps `sentence.ErrUnsupportedType` |
| wrong type | Segment [0] is not `??<TYPE>`, or the sentence starts with `!` (`Address`) | `*sentence.ParsingError` for segment 0 wrapping `sentence.ErrUnexpectedType` |
| field | Any other bad or missing segment | `*sentence.ParsingError`; `Err` holds the cause when useful (e.g. `strconv.ErrRange`, time range errors) |

`segment.Parser` records the **first** error; every later accessor returns the zero (absent) value
and leaves it unchanged. `Parse` resets all state, and a framing or checksum failure is both
returned and recorded. Accessors never panic, including on negative or too-large indexes. Always
return `p.Err()` at the end of `Parse()` instead of the struct when it is non-nil.

Input rules:

- Trailing `\r` and `\n` characters are ignored; anything else after the checksum is malformed.
- The body must be printable ASCII without a reserved `$` or `!` (a sign of two sentences run
  together); anything else is malformed.
- Deliberately lenient: the 82-character limit is not enforced, and addresses, enum values and
  units match case-insensitively.
- Numeric segments must be plain decimals: `NaN`, `Inf`, exponents and hex are rejected.
- Too few segments is an error.

## Enum Pattern

- All enums are `int`-based and use `iota + 1` — zero is never a valid enum value; it means the
  field was empty (not present).
- Constants are named `<Value><Type>` (e.g. `ValidDataStatus`, `Fix3DMode`), and their docs give
  their NMEA text.
- Each enum has exactly three methods, written by hand on top of `internal/enum` (see the template
  above): `String`, `MarshalText` and `UnmarshalText`. The zero value is `""` in all three, so a
  struct with an absent enum round-trips through JSON. There is no generated code.
- Enums shared by several sentences (`DataStatus`, `Mode`) live in the `sentence` package.

---

## Verification

Treat any change as incomplete until **`make test lint cover:check`** passes (it includes the
corpus test). Run `make fuzz` and `make crosscheck` after changing parsing code.

The module declares `go 1.22` and CI tests on Go 1.22.x and the latest release: do not use
language or library features newer than Go 1.22 (e.g. range-over-func iterators, `iter`,
`t.Context()`). Developer tools (`make setup`) may require a newer Go.

| Command | Purpose |
|---|---|
| `make test` | `go test -race ./...` |
| `make lint` | golangci-lint, including doc comments on every exported identifier (run `make setup` first) |
| `make cover:check` | fail if any package is below 95% statement coverage |
| `make fuzz` | run every fuzz target for `FUZZTIME` (default 30s) each |
| `make crosscheck` | compare with github.com/adrianmo/go-nmea over `testdata/corpus` (needs network for the first run) |
| `make vuln` | govulncheck |
| `make fmt` | goimports formatting |
| `make setup` | install golangci-lint, goimports, gocyclo, govulncheck into `./bin` |

---

## Documentation Maintenance

After any structural change, update the corresponding documentation:

| Change made | What to review/update |
|---|---|
| New sentence sub-package added | Project Structure tree in this file; `nmea.go`; README tables |
| New field added to a sentence struct | Field comments (element index, unit, range, absence, NMEA version) |
| New enum type added or renamed | enum.go: constant docs, the names table, the three methods |
| New accessor added to `segment.Parser` | Its doc comment; the template above if it is a new pattern |
| Interface `NMEASentence` changed | All sentence structs (each has a compile-time check) |
| Error contract changed | `sentence/errors.go`, `nmeatest.Classify`, the table above, README |
| Corpus log added | `testdata/corpus/README.md` (source, license, receiver) |
| New convention established | Conventions sections in this file |

Only update docs when something has genuinely changed — no cosmetic edits.

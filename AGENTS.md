# AGENTS.md — mab-go/nmea

This file is the authoritative briefing for any AI agent working on this project. Read it in full before writing any code or making any changes.

---

## Project Summary

`mab-go/nmea` is a Go library for parsing NMEA 0183 sentences from GPS and navigation data streams. The module path is `github.com/mab-go/nmea` and the project lives at `/home/matt/Projects/mab-go/nmea`.

Each NMEA sentence type is implemented as its own sub-package under `sentence/`. Adding a new sentence type is the primary extension workflow — follow the patterns in `sentence/gpgga/` exactly.

---

## Project Structure

```
nmea.go                    — package doc only; no logic
sentence/
  sentence.go              — NMEASentence interface
  checksum.go              — VerifyChecksum (called by SegmentParser.Parse)
  checksum_test.go
  errors.go                — ParsingError type
  errors_test.go
  parser.go                — SegmentParser: Parse, As*, Require* methods
  parser_test.go
  fixtures_test.go         — inline real-device fixtures for the checksum and parser tests
  gpgga/                   — GPS fix data (GPGGA)
    gpgga.go               — GPGGA struct, GetSentenceType(), Parse()
    parser.go              — SegmentParser embedding sentence.SegmentParser
    enum.go                — NorthSouth, EastWest, FixQuality types + //go:generate
    enum_gen.go            — generated; do not edit by hand
    gpgga_test.go          — inline Go test data (goodTestData, badTestData maps)
  gpgll/                   — Geographic position (GPGLL)
    gpgll.go / parser.go / enum.go / enum_gen.go / gpgll_test.go
  gpgsa/                   — GPS DOP and active satellites (GPGSA)
    gpgsa.go / parser.go / enum.go / enum_gen.go / gpgsa_test.go
  gpvtg/                   — Track made good and ground speed (GPVTG)
    gpvtg.go / parser.go / enum.go / enum_gen.go / gpvtg_test.go
tools/
  cover-check.sh           — per-package coverage floor, generated code excluded (make cover:check)
.agents/
  skills/                  — agent skills (symlinked from .claude/skills)
.claude/
  skills/                  — symlink → ../.agents/skills/
Makefile                   — build, test, lint, fmt, generate targets
.golangci.yaml             — golangci-lint v2 config
CLAUDE.md                  — symlink → AGENTS.md
```

---

## Adding a New Sentence Type

Create `sentence/<TYPE>/` (lowercase, e.g. `gprmc`) with these five files:

### `<TYPE>.go`

```go
package <TYPE>

import "github.com/mab-go/nmea/sentence"

type <TYPE> struct {
    // Each field comment must note the sentence element index, e.g.:
    // FixTime is ... It is element [1] of a <TYPE> sentence.
    FieldName FieldType
    // ...
}

func (s <TYPE>) GetSentenceType() string { return "<TYPE>" }

// Ensure <TYPE> implements NMEASentence
var _ sentence.NMEASentence = <TYPE>{}

func Parse(s string) (*<TYPE>, error) {
    segments := &SegmentParser{}
    if err := segments.Parse(s); err != nil {
        return nil, err
    }

    segments.RequireType("<TYPE>")
    result := &<TYPE>{
        FieldName: segments.AsFieldType(1),
        UnitField: segments.RequireStringOrEmpty(2, "M"), // fixed unit, empty when value absent
        // ...
    }

    if segments.SegmentCount() > 9 { // optional trailing field added in a later NMEA version
        result.NewerField = segments.AsFieldType(9)
    }

    if err := segments.Err(); err != nil {
        return nil, err
    }

    return result, nil
}
```

### `enum.go`

```go
package <TYPE>

type MyEnum int

const (
    ValueA MyEnum = iota + 1 // A
    ValueB                    // B
)

//go:generate go run github.com/dmarkham/enumer@v1.7.2 -type=MyEnum -text -linecomment -transform=first-upper -output=enum_gen.go
```

Run `make generate` after creating or modifying `enum.go` to regenerate `enum_gen.go`. Commit `enum_gen.go`.

### `parser.go`

Embed `sentence.SegmentParser` and add one method per enum field. Each method delegates to the
generic `sentence.AsEnum`; do **not** add an `err` field or override `Err()` — all errors must be
recorded in the embedded parser so that the first error wins.

```go
package <TYPE>

import "github.com/mab-go/nmea/sentence"

type SegmentParser struct {
    sentence.SegmentParser
}

func (p *SegmentParser) AsMyEnum(i int8) MyEnum {
    return sentence.AsEnum(&p.SegmentParser, i, "a MyEnum", MyEnumString)
}
```

### `<TYPE>_test.go`

Use inline Go test data (maps, not YAML) — see `gpgga/gpgga_test.go` for the exact pattern:

- `goodTestData` — map of title → `testVec{input, expected, ""}` covering real device samples,
  including the no-fix form receivers emit before acquiring a fix (empty fields) and any older or
  newer NMEA-version variants (missing or extra trailing fields)
- `badTestData` — map of title → `testVec{input, zero-value, errMsg}` with one bad field per case
- `TestParse_goodData`, `TestParse_badSegments`, `TestParse_invalidChecksum`, `TestGetSentenceType`
- `TestParse_errorKinds` (`errors.Is` against each `sentence.Err*` sentinel),
  `TestParse_badSegmentsAreParsingErrors`, and `TestParse_lineTerminators`
- `ExampleParse` with `// Output:` comment

All test data is inline Go; the module has no dependencies, test-only or otherwise.

---

## SegmentParser Error Pattern

`sentence.SegmentParser` records the **first** error; every later `As*`/`Require*`/`AsEnum` call
returns the zero value and leaves it unchanged. `Parse` resets all state, and a framing or checksum
failure is both returned and recorded. Accessors never panic, including on negative or too-large
indexes. Always call `segments.Err()` at the end of `Parse()` before returning the struct.

Error kinds (callers rely on these, so keep them stable):

| Condition | Error |
|---|---|
| Not framed as `$…*hh` (no `$`, no checksum, non-hex checksum) | wraps `sentence.ErrMalformedSentence` |
| Checksum mismatch | wraps `sentence.ErrChecksumMismatch` |
| Segment [0] is the wrong sentence type (`RequireType`) | `*sentence.ParsingError` wrapping `sentence.ErrUnexpectedType` |
| Any other bad or missing segment | `*sentence.ParsingError`; `Err` holds the cause when useful (e.g. `strconv.ErrRange`, NMEATime range errors) |

Input rules:

- A trailing `\r\n` / `\n` is ignored; anything else after the checksum is malformed.
- The body must be printable ASCII without a reserved `$` or `!` (a sign of two sentences run
  together); anything else is malformed.
- Deliberately lenient: the 82-character limit is not enforced, and sentence types, enum values
  and units match case-insensitively.
- Empty segments mean "not available" and yield zero values without error (enums: the zero value,
  which no named constant uses; units via `RequireStringOrEmpty`: `""`). Use `RequireString` only
  for segments that may never be empty.
- Numeric segments must be plain decimals: `NaN`, `Inf`, exponents and hex are rejected.
- Too few segments is an error; extra trailing segments are ignored. Fields added in later NMEA
  versions are read conditionally via `SegmentCount()`.

## Enum Pattern

- All enums are `int`-based and use `iota + 1` — zero is never a valid enum value; it means the
  field was empty (not present).
- Line comments on each constant (e.g., `// N`) are the string representations used by `enumer`.
- Generated file is always named `enum_gen.go` and is committed, not gitignored.
- `enumer` flags: `-text -linecomment -transform=first-upper`; list all types in a single `-type=A,B,C` flag.

---

## Verification

Treat any change as incomplete until **`make test lint cover:check`** passes. Run `make generate` whenever `enum.go` is created or modified.

The module declares `go 1.22` and CI tests on Go 1.22.x and the latest release: do not use
language or library features newer than Go 1.22 (e.g. range-over-func iterators, `iter`,
`t.Context()`). Developer tools (`make setup`, `make generate`) may require a newer Go.

| Command | Purpose |
|---|---|
| `make test` | `go test -race ./...` |
| `make lint` | golangci-lint, including doc comments on every exported identifier (run `make setup` first) |
| `make cover:check` | fail if any package is below 95% statement coverage, generated code excluded |
| `make fuzz` | run every fuzz target for `FUZZTIME` (default 30s) each |
| `make vuln` | govulncheck |
| `make generate` | regenerate `enum_gen.go` files (enumer needs Go 1.25+ to run) |
| `make fmt` | goimports formatting |
| `make setup` | install golangci-lint, goimports, gocyclo, govulncheck into `./bin` |

---

## Documentation Maintenance

After any structural change, update the corresponding documentation:

| Change made | What to review/update |
|---|---|
| New sentence sub-package added | Project Structure tree in this file |
| New field added to a sentence struct | Field comments (include element index) |
| New enum type added or renamed | enum.go line comments, re-run `make generate` |
| New `As*` method added to `sentence.SegmentParser` | parser.go doc comment |
| Interface `NMEASentence` changed | All sentence structs (each has a compile-time check) |
| New convention established | Conventions sections in this file |

Only update docs when something has genuinely changed — no cosmetic edits.

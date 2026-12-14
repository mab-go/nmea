package sentence

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// --- Public ------------------------------------------------------------------

// SegmentParser provides functionality for parsing individual segments (comma-separated fields) of
// an NMEA sentence.
//
// Its accessor methods (As*, Require*) follow a "first error wins" rule: the first failure is
// recorded and reported by Err, and every later call returns the zero value without changing the
// recorded error. This lets a sentence be decoded in a single composite literal followed by one
// error check. Unless documented otherwise, an empty segment yields the zero value with no error,
// because NMEA uses empty fields for data that is not available (e.g. position before a fix).
//
// A negative or too-large segment index is recorded as a [*ParsingError]; accessors never panic.
type SegmentParser struct {
	segments []string
	err      error
}

// Parse verifies the framing and checksum of the NMEA sentence s (see [VerifyChecksum]) and splits
// it into segments. Any state from a previous call, including a recorded error, is discarded. If s
// is invalid, the error is returned and also recorded, so later accessor calls no-op and Err
// reports it.
func (p *SegmentParser) Parse(s string) error {
	*p = SegmentParser{}

	body, err := verifyChecksum(s)
	if err != nil {
		p.err = err

		return err
	}

	p.segments = strings.Split(body, ",")

	return nil
}

// Err returns the first error recorded by Parse or by an accessor method, or nil.
func (p *SegmentParser) Err() error {
	return p.err
}

// SegmentCount returns the number of segments in the parsed sentence, including segment [0] (the
// sentence type). Use it to detect optional trailing fields that older NMEA versions omit.
func (p *SegmentParser) SegmentCount() int {
	return len(p.segments)
}

// AsFloat32 parses the sentence segment at the specified index as a float32 value. The segment must
// be a plain decimal number (an optional sign, digits, and an optional fractional part); exponents,
// hexadecimal, "NaN", and "Inf" are rejected. If p.Err() is not nil, this function returns 0 and
// leaves the error unchanged. An empty segment returns 0 with no error.
func (p *SegmentParser) AsFloat32(i int8) float32 {
	return float32(p.asFloat(i, 32))
}

// AsFloat64 parses the sentence segment at the specified index as a float64 value. The segment must
// be a plain decimal number (an optional sign, digits, and an optional fractional part); exponents,
// hexadecimal, "NaN", and "Inf" are rejected. If p.Err() is not nil, this function returns 0 and
// leaves the error unchanged. An empty segment returns 0 with no error.
func (p *SegmentParser) AsFloat64(i int8) float64 {
	return p.asFloat(i, 64)
}

// AsInt8 parses the sentence segment at the specified index as an int8 value. If p.Err() is not
// nil, this function returns 0 and leaves the error unchanged. An empty segment returns 0 with no
// error.
func (p *SegmentParser) AsInt8(i int8) int8 {
	return int8(p.asInt(i, 8))
}

// AsInt8InRange parses the sentence segment at the specified index as an int8 value and ensures
// that it matches one of the required values in the range from l to u (lower and upper bound
// inclusive). If p.Err() is not nil, this function returns 0 and leaves the error unchanged. An
// empty segment returns 0 with no error.
func (p *SegmentParser) AsInt8InRange(i int8, l int8, u int8) int8 {
	val := p.AsInt8(i)
	if p.err != nil || p.segments[i] == "" {
		return 0
	}

	if val < l || val > u {
		p.fail(i, fmt.Sprintf("must be within range [%d, %d] but was %s", l, u, p.segments[i]), nil)

		return 0
	}

	return val
}

// AsInt16 parses the sentence segment at the specified index as an int16 value. If p.Err() is not
// nil, this function returns 0 and leaves the error unchanged. An empty segment returns 0 with no
// error.
func (p *SegmentParser) AsInt16(i int8) int16 {
	return int16(p.asInt(i, 16))
}

// AsInt32 parses the sentence segment at the specified index as an int32 value. If p.Err() is not
// nil, this function returns 0 and leaves the error unchanged. An empty segment returns 0 with no
// error.
func (p *SegmentParser) AsInt32(i int8) int32 {
	return int32(p.asInt(i, 32))
}

// AsNMEATime parses the sentence segment at the specified index as an NMEATime value. If p.Err()
// is not nil, this function returns NMEATime{} and leaves the error unchanged. An empty segment
// returns NMEATime{} with no error. On failure, the recorded [*ParsingError] wraps the reason the
// time was rejected.
func (p *SegmentParser) AsNMEATime(i int8) NMEATime {
	seg, ok := p.segment(i)
	if !ok || seg == "" {
		return NMEATime{}
	}

	t, err := parseNMEATime(seg)
	if err != nil {
		p.fail(i, fmt.Sprintf("must be parsable as an NMEATime but was %q", seg), err)

		return NMEATime{}
	}

	return t
}

// AsString returns the sentence segment at the specified index. If p.Err() is not nil, this
// function returns "" and leaves the error unchanged.
func (p *SegmentParser) AsString(i int8) string {
	seg, _ := p.segment(i)

	return seg
}

// RequireType ensures that segment [0], the sentence type (e.g. "GPGGA"), matches t
// (case-insensitive). On a mismatch, the recorded [*ParsingError] wraps [ErrUnexpectedType]. If
// p.Err() is not nil, this function does nothing.
func (p *SegmentParser) RequireType(t string) {
	seg, ok := p.segment(0)
	if !ok {
		return
	}

	if !strings.EqualFold(t, seg) {
		p.fail(0, fmt.Sprintf("must be %q (case insensitive) but was %q", t, seg), ErrUnexpectedType)
	}
}

// RequireString parses the sentence segment at the specified index as a string value and ensures
// that it matches the required value s (case-insensitive). An empty segment does not match. If
// p.Err() is not nil, this function returns an empty string and leaves the error unchanged.
func (p *SegmentParser) RequireString(i int8, s string) string {
	seg, ok := p.segment(i)
	if !ok {
		return ""
	}

	if !strings.EqualFold(s, seg) {
		p.fail(i, fmt.Sprintf("must be %q (case insensitive) but was %q", s, seg), nil)

		return ""
	}

	return seg
}

// RequireStringOrEmpty is like RequireString, but it also accepts an empty segment, for which it
// returns "". Use it for fields such as units of measure that are fixed when present but are left
// empty when their associated value is not available.
func (p *SegmentParser) RequireStringOrEmpty(i int8, s string) string {
	seg, ok := p.segment(i)
	if !ok || seg == "" {
		return ""
	}

	if !strings.EqualFold(s, seg) {
		p.fail(i, fmt.Sprintf("must be %q (case insensitive) or empty but was %q", s, seg), nil)

		return ""
	}

	return seg
}

// RequireStrings parses the sentence segment at the specified index as a string value and ensures
// that it matches one of the required values in s (case-insensitive). If p.Err() is not nil, this
// function returns an empty string and leaves the error unchanged.
func (p *SegmentParser) RequireStrings(i int8, s []string) string {
	seg, ok := p.segment(i)
	if !ok {
		return ""
	}

	for _, st := range s {
		if strings.EqualFold(st, seg) {
			return seg // The value matches
		}
	}

	// We didn't find a match
	p.fail(i, fmt.Sprintf("must be one of %v (case insensitive) but was %q", s, seg), nil)

	return ""
}

// AsEnum parses the sentence segment at the specified index of p using parse, which is typically
// an enumer-generated <Type>String function. It is the building block for the enum accessors of
// sentence sub-packages, and it follows the same rules as the SegmentParser methods: if p.Err() is
// not nil, it returns the zero value of T and leaves the error unchanged; an empty segment returns
// the zero value of T with no error (enum types in this module start at iota + 1, so zero means
// "field not present"); and a value that parse rejects is recorded as a [*ParsingError]. name
// describes T in error messages, e.g. "a NorthSouth". T is constrained to int-based types because
// every enum type in this module is declared as "type X int".
//
//nolint:ireturn // T is a concrete enum type at every call site, not an interface.
func AsEnum[T ~int](p *SegmentParser, i int8, name string, parse func(string) (T, error)) T {
	var zero T

	seg, ok := p.segment(i)
	if !ok || seg == "" {
		return zero
	}

	val, err := parse(seg)
	if err != nil {
		p.fail(i, fmt.Sprintf("must be parsable as %s but was %q", name, seg), nil)

		return zero
	}

	return val
}

// --- Private -----------------------------------------------------------------

// segment returns the segment at index i. It returns ok == false if an error has already been
// recorded, or if i is out of range (in which case it records an error).
func (p *SegmentParser) segment(i int8) (string, bool) {
	if p.err != nil {
		return "", false // There's already an error; exit early.
	}

	if i < 0 || int(i) >= len(p.segments) {
		p.fail(i, fmt.Sprintf("is out of range (sentence has %d segments)", len(p.segments)), nil)

		return "", false
	}

	return p.segments[i], true
}

// fail records a *ParsingError for segment i unless an error has already been recorded.
func (p *SegmentParser) fail(i int8, msg string, cause error) {
	if p.err == nil {
		p.err = &ParsingError{Segment: i, Message: msg, Err: cause}
	}
}

func (p *SegmentParser) asFloat(i int8, bitSize int) float64 {
	seg, ok := p.segment(i)
	if !ok || seg == "" {
		return 0
	}

	msg := fmt.Sprintf("must be parsable as a float%d but was %q", bitSize, seg)
	if !isDecimal(seg) {
		p.fail(i, msg, nil)

		return 0
	}

	val, err := strconv.ParseFloat(seg, bitSize)
	if err != nil {
		p.fail(i, msg, numErrCause(err))

		return 0
	}

	return val
}

func (p *SegmentParser) asInt(i int8, bitSize int) int64 {
	seg, ok := p.segment(i)
	if !ok || seg == "" {
		return 0
	}

	val, err := strconv.ParseInt(seg, 10, bitSize)
	if err != nil {
		p.fail(i, fmt.Sprintf("must be parsable as an int%d but was %q", bitSize, seg), numErrCause(err))

		return 0
	}

	return val
}

// numErrCause returns strconv.ErrRange if err reports a value out of range, and nil otherwise: a
// syntax error adds nothing to the ParsingError message, but an out-of-range value is worth
// distinguishing from garbage.
func numErrCause(err error) error {
	if errors.Is(err, strconv.ErrRange) {
		return strconv.ErrRange
	}

	return nil
}

// isDecimal reports whether s is a plain decimal number as used in NMEA numeric fields: an optional
// sign, then digits with at most one decimal point (e.g. "-24.1", "07618.550", "01.", ".5").
// Exponents, hexadecimal, "NaN", "Inf", and digit separators are rejected.
func isDecimal(s string) bool {
	if s != "" && (s[0] == '+' || s[0] == '-') {
		s = s[1:]
	}

	digits, dot := 0, false
	for i := range len(s) {
		switch c := s[i]; {
		case c >= '0' && c <= '9':
			digits++
		case c == '.' && !dot:
			dot = true
		default:
			return false
		}
	}

	return digits > 0
}

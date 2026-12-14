// Package segment splits NMEA 0183 sentences into segments (comma-separated fields) and converts
// segments to typed values. It is the parsing engine shared by the sentence packages.
package segment

import (
	"encoding"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/mab-go/nmea/sentence"
)

// Parser splits an NMEA sentence into segments and converts segments to typed values.
//
// Its accessors follow a "first error wins" rule: the first failure is recorded and reported by
// Err, and every later call returns the zero value without changing the recorded error. This lets
// a sentence be decoded in a single composite literal followed by one error check. Every failure
// is recorded as a [*sentence.ParsingError]. Accessors never panic, whatever the index.
//
// Unless documented otherwise, an empty segment yields an absent (zero) value without error,
// because NMEA uses empty fields for data that is not available.
type Parser struct {
	segments     []string
	encapsulated bool // the sentence starts with "!" (an encapsulation sentence), not "$"
	err          error
}

// Parse verifies the framing and checksum of the NMEA sentence s (see [sentence.VerifyChecksum])
// and splits it into segments. Any state from a previous call is discarded. If s is invalid, the
// error is returned and also recorded, so later accessor calls no-op and Err reports it.
func (p *Parser) Parse(s string) error {
	*p = Parser{}

	if err := sentence.VerifyChecksum(s); err != nil {
		p.err = err

		return err
	}

	s = strings.TrimRight(s, "\r\n")
	p.segments = strings.Split(s[1:len(s)-3], ",") // drop "$" (or "!") and "*hh"
	p.encapsulated = s[0] == '!'

	return nil
}

// Err returns the first error recorded by Parse or by an accessor, or nil.
func (p *Parser) Err() error {
	return p.err
}

// SegmentCount returns the number of segments in the parsed sentence, including segment [0] (the
// address field). Use it to detect optional trailing fields that older NMEA versions omit.
func (p *Parser) SegmentCount() int {
	return len(p.segments)
}

// Address verifies that segment [0], the address field, is a talker ID (two ASCII letters, not
// "P" for proprietary) followed by formatter (case-insensitive), in a sentence that starts with
// "$", and returns the talker ID in upper case. On a mismatch, or for an encapsulation sentence
// (one that starts with "!"), it records a [*sentence.ParsingError] that wraps
// [sentence.ErrUnexpectedType].
func (p *Parser) Address(formatter string) string {
	seg, ok := p.segment(0)
	if !ok {
		return ""
	}

	if p.encapsulated {
		msg := fmt.Sprintf("must be %q after \"$\" but was %q after \"!\" (an encapsulation sentence)", "??"+formatter, seg)
		p.fail(0, msg, sentence.ErrUnexpectedType)

		return ""
	}

	if !IsAddress(seg) || !strings.EqualFold(seg[2:], formatter) {
		msg := fmt.Sprintf("must be %q (any talker, case insensitive) but was %q", "??"+formatter, seg)
		p.fail(0, msg, sentence.ErrUnexpectedType)

		return ""
	}

	return strings.ToUpper(seg[:2])
}

// IsAddress reports whether s is a standard (non-proprietary) address field: a two-letter talker
// ID that does not start with "P", followed by a three-letter sentence formatter.
func IsAddress(s string) bool {
	if len(s) != 5 || s[0] == 'P' || s[0] == 'p' {
		return false
	}

	for i := range len(s) {
		if c := s[i] | 0x20; c < 'a' || c > 'z' { // ASCII letters only, either case
			return false
		}
	}

	return true
}

// Raw returns segment i as is.
func (p *Parser) Raw(i int) string {
	seg, _ := p.segment(i)

	return seg
}

// OptionalFloat parses segment i as a plain decimal number (an optional sign, digits, and an
// optional fractional part) within [lo, hi]. Exponents, hexadecimal, "NaN", and "Inf" are
// rejected. Pass math.Inf for an open bound.
func (p *Parser) OptionalFloat(i int, lo, hi float64) sentence.Optional[float64] {
	seg, ok := p.segment(i)
	if !ok || seg == "" {
		return sentence.Optional[float64]{}
	}

	v, ok := p.decimal(i, seg)
	if !ok {
		return sentence.Optional[float64]{}
	}

	if v < lo || v > hi {
		p.fail(i, floatRangeMsg(lo, hi, seg), nil)

		return sentence.Optional[float64]{}
	}

	return sentence.Optional[float64]{V: v, Valid: true}
}

// Measure is OptionalFloat for a value in segment i whose unit or reference is given by segment j,
// which must be unit (case-insensitive) or empty. Examples are GGA altitude ("545.4,M") and VTG
// course ("054.7,T").
func (p *Parser) Measure(i, j int, unit string, lo, hi float64) sentence.Optional[float64] {
	v := p.OptionalFloat(i, lo, hi)

	seg, ok := p.segment(j)
	if ok && seg != "" && !strings.EqualFold(seg, unit) {
		p.fail(j, fmt.Sprintf("must be %q or empty but was %q", unit, seg), nil)
	}

	return v
}

// OptionalInt parses segment i as a decimal integer within [lo, hi]. Pass math.MinInt or
// math.MaxInt for an open bound.
func (p *Parser) OptionalInt(i int, lo, hi int) sentence.Optional[int] {
	seg, ok := p.segment(i)
	if !ok || seg == "" {
		return sentence.Optional[int]{}
	}

	v, err := strconv.Atoi(seg)
	if err != nil {
		p.fail(i, fmt.Sprintf("must be an integer but was %q", seg), numErrCause(err))

		return sentence.Optional[int]{}
	}

	if v < lo || v > hi {
		p.fail(i, intRangeMsg(lo, hi, seg), nil)

		return sentence.Optional[int]{}
	}

	return sentence.Optional[int]{V: v, Valid: true}
}

// RequiredInt is OptionalInt for a segment that must not be empty.
func (p *Parser) RequiredInt(i int, lo, hi int) int {
	if seg, ok := p.segment(i); ok && seg == "" {
		p.fail(i, "must not be empty", nil)

		return 0
	}

	return p.OptionalInt(i, lo, hi).V
}

// OptionalTime parses segment i as an [sentence.NMEATime] in (h)hmmss[.sss] format. On failure,
// the recorded error wraps the reason the time was rejected.
func (p *Parser) OptionalTime(i int) sentence.Optional[sentence.NMEATime] {
	seg, ok := p.segment(i)
	if !ok || seg == "" {
		return sentence.Optional[sentence.NMEATime]{}
	}

	t, err := parseNMEATime(seg)
	if err != nil {
		p.fail(i, fmt.Sprintf("must be a time in hhmmss.sss format but was %q", seg), err)

		return sentence.Optional[sentence.NMEATime]{}
	}

	return sentence.Optional[sentence.NMEATime]{V: t, Valid: true}
}

// OptionalDate parses segment i as an [sentence.NMEADate] in ddmmyy format. On failure, the
// recorded error wraps the reason the date was rejected.
func (p *Parser) OptionalDate(i int) sentence.Optional[sentence.NMEADate] {
	seg, ok := p.segment(i)
	if !ok || seg == "" {
		return sentence.Optional[sentence.NMEADate]{}
	}

	d, err := parseNMEADate(seg)
	if err != nil {
		p.fail(i, fmt.Sprintf("must be a date in ddmmyy format but was %q", seg), err)

		return sentence.Optional[sentence.NMEADate]{}
	}

	return sentence.Optional[sentence.NMEADate]{V: d, Valid: true}
}

// Latitude parses a latitude in ddmm.mmmm format (at least two digits of degrees) in segment i
// with its hemisphere ("N" or "S") in segment j, and returns signed decimal degrees (south is
// negative). See Signed for the rules on empty segments, and degreesMinutes for the value.
func (p *Parser) Latitude(i, j int) sentence.Optional[float64] {
	return p.hemisphere(i, j, "N", "S", func(seg string) (float64, bool) {
		return p.degreesMinutes(i, seg, 2, 90)
	})
}

// Longitude parses a longitude in dddmm.mmmm format (at least three digits of degrees) in segment
// i with its hemisphere ("E" or "W") in segment j, and returns signed decimal degrees (west is
// negative). See Signed for the rules on empty segments, and degreesMinutes for the value.
func (p *Parser) Longitude(i, j int) sentence.Optional[float64] {
	return p.hemisphere(i, j, "E", "W", func(seg string) (float64, bool) {
		return p.degreesMinutes(i, seg, 3, 180)
	})
}

// Signed parses an unsigned decimal number in segment i with its direction (pos or neg,
// case-insensitive) in segment j, and returns it signed (neg is negative). An example is RMC
// magnetic variation ("015.5,E"). If segment i is empty, the value is absent and segment j must be
// empty, pos or neg (receivers send e.g. ",,W" when they do not know the value); if only segment j
// is empty, it is an error.
func (p *Parser) Signed(i, j int, pos, neg string) sentence.Optional[float64] {
	if seg, ok := p.segment(i); ok && seg == "" {
		dir, ok := p.segment(j)
		if ok && dir != "" && !strings.EqualFold(dir, pos) && !strings.EqualFold(dir, neg) {
			p.fail(j, fmt.Sprintf("must be %q or %q but was %q", pos, neg, dir), nil)
		}

		return sentence.Optional[float64]{}
	}

	return p.hemisphere(i, j, pos, neg, func(seg string) (float64, bool) {
		if seg[0] == '+' || seg[0] == '-' {
			p.fail(i, fmt.Sprintf("must be an unsigned decimal number but was %q", seg), nil)

			return 0, false
		}

		return p.decimal(i, seg)
	})
}

// Enum parses segment i of p as an enum of type T, with T's UnmarshalText method (which, for the
// enum types of this module, reads the NMEA text of a value in either case). An empty segment
// returns the zero value of T without error (zero means "field not present"). name describes T in
// error messages, e.g. "a FixQuality". Call it as Enum[gga.FixQuality](p, 6, "a FixQuality").
//
//nolint:ireturn // T is a concrete enum type at every call site, not an interface.
func Enum[T any, PT interface {
	*T
	encoding.TextUnmarshaler
}](p *Parser, i int, name string) T {
	var val T

	seg, ok := p.segment(i)
	if !ok || seg == "" {
		return val
	}

	if err := PT(&val).UnmarshalText([]byte(seg)); err != nil {
		p.fail(i, fmt.Sprintf("must be %s but was %q", name, seg), nil)

		var zero T

		return zero
	}

	return val
}

// OptionalHexDigit returns segment i, which must be empty or a single hexadecimal digit ("0" to
// "9", "A" to "F", either case) whose value is within [lo, hi]. NMEA 4.10 uses such digits for its
// system and signal IDs.
func (p *Parser) OptionalHexDigit(i int, lo, hi int) sentence.Optional[int] {
	seg, ok := p.segment(i)
	if !ok || seg == "" {
		return sentence.Optional[int]{}
	}

	v, err := strconv.ParseUint(seg, 16, 8)
	if len(seg) != 1 || err != nil {
		p.fail(i, fmt.Sprintf("must be a hexadecimal digit but was %q", seg), nil)

		return sentence.Optional[int]{}
	}

	if int(v) < lo || int(v) > hi {
		p.fail(i, intRangeMsg(lo, hi, seg), nil)

		return sentence.Optional[int]{}
	}

	return sentence.Optional[int]{V: int(v), Valid: true}
}

// Fail records a *sentence.ParsingError for segment i with message msg (which, like every other
// message, follows "sentence segment [i] "), unless an error has already been recorded. Use it for
// rules that span several segments, such as a group of fields that must be present together.
func (p *Parser) Fail(i int, msg string) {
	p.fail(i, msg, nil)
}

// --- Private -----------------------------------------------------------------

// segment returns segment i. It returns ok == false if an error has already been recorded, or if i
// is out of range (in which case it records an error).
func (p *Parser) segment(i int) (string, bool) {
	if p.err != nil {
		return "", false
	}

	if i < 0 || i >= len(p.segments) {
		p.fail(i, fmt.Sprintf("is missing (the sentence has %d segments)", len(p.segments)), nil)

		return "", false
	}

	return p.segments[i], true
}

// fail records a *sentence.ParsingError for segment i unless an error has already been recorded.
func (p *Parser) fail(i int, msg string, cause error) {
	if p.err == nil {
		p.err = &sentence.ParsingError{Segment: i, Message: msg, Err: cause}
	}
}

// decimal parses seg, the non-empty segment i, as a plain decimal number.
func (p *Parser) decimal(i int, seg string) (float64, bool) {
	msg := fmt.Sprintf("must be a decimal number but was %q", seg)
	if !isDecimal(seg) {
		p.fail(i, msg, nil)

		return 0, false
	}

	v, err := strconv.ParseFloat(seg, 64)
	if err != nil {
		p.fail(i, msg, numErrCause(err))

		return 0, false
	}

	return positiveZero(v), true
}

// positiveZero returns v, or +0 if v is -0 (as parsed from "-0" or "-0.0", or negated from 0), so
// that no zero prints as "-0".
func positiveZero(v float64) float64 {
	if v == 0 {
		return 0
	}

	return v
}

// hemisphere implements the value/direction pair rules of Latitude, Longitude, and Signed. value
// parses the non-empty segment i and records its own errors.
func (p *Parser) hemisphere(i, j int, pos, neg string, value func(string) (float64, bool)) sentence.Optional[float64] {
	seg, ok := p.segment(i)
	if !ok {
		return sentence.Optional[float64]{}
	}

	dir, ok := p.segment(j)
	if !ok {
		return sentence.Optional[float64]{}
	}

	if seg == "" {
		if dir != "" {
			p.fail(i, fmt.Sprintf("must not be empty when segment [%d] is %q", j, dir), nil)
		}

		return sentence.Optional[float64]{}
	}

	v, ok := value(seg)
	if !ok {
		return sentence.Optional[float64]{}
	}

	switch {
	case strings.EqualFold(dir, pos):
		return sentence.Optional[float64]{V: v, Valid: true}
	case strings.EqualFold(dir, neg):
		return sentence.Optional[float64]{V: positiveZero(-v), Valid: true}
	case dir == "":
		p.fail(j, fmt.Sprintf("must not be empty when segment [%d] is %q", i, seg), nil)
	default:
		p.fail(j, fmt.Sprintf("must be %q or %q but was %q", pos, neg, dir), nil)
	}

	return sentence.Optional[float64]{}
}

// degreesMinutes parses seg, the non-empty segment i, as an unsigned angle of at most maxDeg
// degrees in ddmm.mmmm format: at least degDigits digits of degrees, two digits of whole minutes
// and optional decimals of minutes. It returns decimal degrees. The minimum number of digits keeps
// decimal degrees (e.g. "48.1173") from being read as minutes. Exactly 60 minutes is accepted
// (e.g. "4860.000" is 49 degrees): receivers round 59.99999 minutes to it, and some MTK receivers
// report the position 8960.0000,N before their first fix. The minutes are parsed separately from
// the degrees, so no precision is lost to large values.
func (p *Parser) degreesMinutes(i int, seg string, degDigits, maxDeg int) (float64, bool) {
	whole := strings.IndexByte(seg, '.')
	if whole < 0 {
		whole = len(seg)
	}

	if seg[0] == '+' || seg[0] == '-' || !isDecimal(seg) || whole < degDigits+2 {
		format := strings.Repeat("d", degDigits) + "mm.mmmm"
		p.fail(i, fmt.Sprintf("must be an angle in %s format but was %q", format, seg), nil)

		return 0, false
	}

	split := whole - 2 // the degrees are everything before the two digits of whole minutes

	deg, err := strconv.Atoi(seg[:split])
	if err != nil || deg > maxDeg {
		p.fail(i, fmt.Sprintf("must be at most %d degrees but was %q", maxDeg, seg), nil)

		return 0, false
	}

	minutes, _ := strconv.ParseFloat(seg[split:], 64) // a valid decimal: seg is one
	if minutes > 60 {
		p.fail(i, fmt.Sprintf("must have at most 60 minutes but was %q", seg), nil)

		return 0, false
	}

	v := float64(deg) + minutes/60
	if v > float64(maxDeg) {
		p.fail(i, fmt.Sprintf("must be at most %d degrees but was %q", maxDeg, seg), nil)

		return 0, false
	}

	return v, true
}

// floatRangeMsg describes the range [lo, hi], where either bound may be infinite.
func floatRangeMsg(lo, hi float64, seg string) string {
	switch {
	case math.IsInf(hi, 1):
		return fmt.Sprintf("must be at least %g but was %q", lo, seg)
	case math.IsInf(lo, -1):
		return fmt.Sprintf("must be at most %g but was %q", hi, seg)
	default:
		return fmt.Sprintf("must be within [%g, %g] but was %q", lo, hi, seg)
	}
}

// intRangeMsg describes the range [lo, hi], where math.MinInt and math.MaxInt are open bounds.
func intRangeMsg(lo, hi int, seg string) string {
	switch {
	case hi == math.MaxInt:
		return fmt.Sprintf("must be at least %d but was %q", lo, seg)
	case lo == math.MinInt:
		return fmt.Sprintf("must be at most %d but was %q", hi, seg)
	default:
		return fmt.Sprintf("must be within [%d, %d] but was %q", lo, hi, seg)
	}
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

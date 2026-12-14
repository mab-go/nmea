// Package nmeatest provides helpers for this module's tests: building sentences with valid
// checksums, classifying errors under the module's error contract, and checking that parsed values
// satisfy their documented invariants.
package nmeatest

import (
	"encoding"
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/mab-go/nmea/sentence"
)

// CoordinateTolerance is the largest difference, in degrees, that AssertCoordinate tolerates
// between an expected and a parsed coordinate (about 0.1 mm on the ground).
const CoordinateTolerance = 1e-9

// WithChecksum frames body as an NMEA sentence: "$" + body + "*" + the checksum of body.
func WithChecksum(body string) string {
	var x byte
	for i := range len(body) {
		x ^= body[i]
	}

	return fmt.Sprintf("$%s*%02X", body, x)
}

// Some returns a present Optional that holds v.
func Some[T any](v T) sentence.Optional[T] {
	return sentence.Optional[T]{V: v, Valid: true}
}

// Category is one of the categories of the module's error contract (see the sentence package).
type Category string

// The categories of the error contract.
const (
	Malformed   Category = "malformed"
	Checksum    Category = "checksum"
	Unsupported Category = "unsupported"
	WrongType   Category = "wrong type"
	Field       Category = "field"
)

// Classify returns the category of a non-nil error returned by a Parse function. It returns false
// if err does not fall into exactly one category, which breaks the error contract.
func Classify(err error) (Category, bool) {
	var found []Category

	if errors.Is(err, sentence.ErrMalformedSentence) {
		found = append(found, Malformed)
	}

	if errors.Is(err, sentence.ErrChecksumMismatch) {
		found = append(found, Checksum)
	}

	if errors.Is(err, sentence.ErrUnsupportedType) {
		found = append(found, Unsupported)
	}

	category, ok := parsingErrorCategory(err)
	if !ok {
		return "", false
	}

	if category != "" {
		found = append(found, category)
	}

	if len(found) != 1 {
		return "", false
	}

	return found[0], true
}

// parsingErrorCategory returns WrongType or Field if err is a *sentence.ParsingError, and "" if it
// is not. It returns false if err wraps ErrUnexpectedType other than for segment [0].
func parsingErrorCategory(err error) (Category, bool) {
	var pe *sentence.ParsingError

	isParsingError := errors.As(err, &pe)
	wrongType := errors.Is(err, sentence.ErrUnexpectedType)

	switch {
	case isParsingError && wrongType && pe.Segment == 0:
		return WrongType, true
	case isParsingError && !wrongType:
		return Field, true
	case wrongType:
		return "", false
	}

	return "", true
}

// IsTalker reports whether s is a talker ID as the parsers return it: two upper-case ASCII
// letters, the first of which is not "P" (which marks proprietary sentences).
func IsTalker(s string) bool {
	return len(s) == 2 && s[0] >= 'A' && s[0] <= 'Z' && s[0] != 'P' && s[1] >= 'A' && s[1] <= 'Z'
}

// CheckRange fails t if o is present and its value is outside [lo, hi] (or is NaN).
func CheckRange[T int | float64](tb testing.TB, name string, o sentence.Optional[T], lo, hi T) {
	tb.Helper()

	inRange := o.V >= lo && o.V <= hi // false for NaN
	if o.Valid && !inRange {
		tb.Errorf("%s = %v is outside [%v, %v]", name, o.V, lo, hi)
	}

	if !o.Valid && o.V != 0 {
		tb.Errorf("%s is absent but holds %v", name, o.V)
	}
}

// CheckTime fails t if o is present and is not a valid time of day.
func CheckTime(tb testing.TB, name string, o sentence.Optional[sentence.NMEATime]) {
	tb.Helper()

	switch {
	case !o.Valid && o.V != (sentence.NMEATime{}):
		tb.Errorf("%s is absent but holds %v", name, o.V)
	case o.Valid && !validTime(o.V):
		tb.Errorf("%s = %+v is not a valid time of day", name, o.V)
	}
}

// validTime reports whether v is a valid time of day; a leap second is valid only at 23:59.
func validTime(v sentence.NMEATime) bool {
	maxSecond := 59
	if v.Hour == 23 && v.Minute == 59 {
		maxSecond = 60
	}

	return upTo(v.Hour, 23) && upTo(v.Minute, 59) && upTo(v.Second, maxSecond) && upTo(v.Millisecond, 999)
}

// upTo reports whether 0 <= v <= hi.
func upTo(v, hi int) bool {
	return v >= 0 && v <= hi
}

// CheckDate fails t if o is present and is not a valid date.
func CheckDate(tb testing.TB, name string, o sentence.Optional[sentence.NMEADate]) {
	tb.Helper()

	v := o.V
	if !o.Valid {
		if v != (sentence.NMEADate{}) {
			tb.Errorf("%s is absent but holds %v", name, v)
		}

		return
	}

	daysInMonth := [12]int{31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	if v.Year < 0 || v.Year > 99 || v.Month < 1 || v.Month > 12 || v.Day < 1 || v.Day > daysInMonth[v.Month-1] {
		tb.Errorf("%s = %+v is not a valid date", name, v)
	}
}

// CheckEnum fails t unless v, an enum value, is the zero value (an empty field) or one of its
// type's values, as reported by its MarshalText method.
func CheckEnum(tb testing.TB, name string, v encoding.TextMarshaler) {
	tb.Helper()

	if _, err := v.MarshalText(); err != nil {
		tb.Errorf("%s is not a valid value: %v", name, err)
	}
}

// AssertCoordinate fails t unless want and got are both absent, or both present and within
// CoordinateTolerance degrees of each other.
func AssertCoordinate(tb testing.TB, name string, want, got sentence.Optional[float64]) {
	tb.Helper()

	if want.Valid != got.Valid || math.Abs(want.V-got.V) > CoordinateTolerance {
		tb.Errorf("%s should be %+v but was %+v", name, want, got)
	}
}

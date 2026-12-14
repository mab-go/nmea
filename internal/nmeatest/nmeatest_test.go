package nmeatest

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/mab-go/nmea/sentence"
)

// recorder is a testing.TB that records failures instead of failing the test.
type recorder struct {
	testing.TB
	failed bool
}

func (r *recorder) Errorf(string, ...any) {
	r.failed = true
}

func TestWithChecksum(t *testing.T) {
	expected := "$GPGLL,4916.45,N,12311.12,W,225444,A*31"
	if actual := WithChecksum("GPGLL,4916.45,N,12311.12,W,225444,A"); actual != expected {
		t.Errorf("expected %q but got %q", expected, actual)
	}
}

func TestSome(t *testing.T) {
	if o := Some(1.5); !o.Valid || o.V != 1.5 {
		t.Errorf("unexpected %+v", o)
	}
}

func TestClassify(t *testing.T) {
	malformed := fmt.Errorf("%w: x", sentence.ErrMalformedSentence)
	tests := []struct {
		err      error
		expected Category
		ok       bool
	}{
		{err: malformed, expected: Malformed, ok: true},
		{err: fmt.Errorf("%w: x", sentence.ErrChecksumMismatch), expected: Checksum, ok: true},
		{err: fmt.Errorf("%w: x", sentence.ErrUnsupportedType), expected: Unsupported, ok: true},
		{err: &sentence.ParsingError{Segment: 0, Err: sentence.ErrUnexpectedType}, expected: WrongType, ok: true},
		{err: &sentence.ParsingError{Segment: 3}, expected: Field, ok: true},
		{err: &sentence.ParsingError{Segment: 0}, expected: Field, ok: true},
		{err: &sentence.ParsingError{Segment: 2, Err: sentence.ErrUnexpectedType}},
		{err: sentence.ErrUnexpectedType},
		{err: &sentence.ParsingError{Segment: 3, Err: malformed}},
		{err: errors.New("something else")},
	}
	for _, tt := range tests {
		t.Run(tt.err.Error(), func(t *testing.T) {
			actual, ok := Classify(tt.err)
			if actual != tt.expected || ok != tt.ok {
				t.Errorf("expected %q, %v but got %q, %v", tt.expected, tt.ok, actual, ok)
			}
		})
	}
}

func TestIsTalker(t *testing.T) {
	tests := map[string]bool{"GP": true, "GN": true, "gp": false, "PG": false, "G": false, "GPS": false, "G1": false}
	for s, expected := range tests {
		if actual := IsTalker(s); actual != expected {
			t.Errorf("IsTalker(%q) should be %v but was %v", s, expected, actual)
		}
	}
}

func TestCheckers(t *testing.T) {
	type check struct {
		name string
		fn   func(tb *recorder)
		fail bool
	}

	none := sentence.Optional[float64]{}
	checks := []check{
		{"range ok", func(tb *recorder) { CheckRange(tb, "x", Some(5), 0, 10) }, false},
		{"range absent", func(tb *recorder) { CheckRange(tb, "x", none, 0, 10) }, false},
		{"range low", func(tb *recorder) { CheckRange(tb, "x", Some(-1), 0, 10) }, true},
		{"range NaN", func(tb *recorder) { CheckRange(tb, "x", Some(math.NaN()), 0, 10) }, true},
		{"range absent with value", func(tb *recorder) {
			CheckRange(tb, "x", sentence.Optional[int]{V: 1}, 0, 10)
		}, true},
		{"time ok", func(tb *recorder) { CheckTime(tb, "t", Some(sentence.NMEATime{Hour: 23, Second: 59})) }, false},
		{"time leap", func(tb *recorder) {
			CheckTime(tb, "t", Some(sentence.NMEATime{Hour: 23, Minute: 59, Second: 60}))
		}, false},
		{"time bad leap", func(tb *recorder) { CheckTime(tb, "t", Some(sentence.NMEATime{Second: 60})) }, true},
		{"time bad hour", func(tb *recorder) { CheckTime(tb, "t", Some(sentence.NMEATime{Hour: 24})) }, true},
		{"time absent", func(tb *recorder) { CheckTime(tb, "t", sentence.Optional[sentence.NMEATime]{}) }, false},
		{"time absent with value", func(tb *recorder) {
			CheckTime(tb, "t", sentence.Optional[sentence.NMEATime]{V: sentence.NMEATime{Hour: 1}})
		}, true},
		{"date ok", func(tb *recorder) { CheckDate(tb, "d", Some(sentence.NMEADate{Day: 29, Month: 2})) }, false},
		{"date bad day", func(tb *recorder) { CheckDate(tb, "d", Some(sentence.NMEADate{Day: 31, Month: 4})) }, true},
		{"date bad month", func(tb *recorder) { CheckDate(tb, "d", Some(sentence.NMEADate{Day: 1, Month: 13})) }, true},
		{"date absent", func(tb *recorder) { CheckDate(tb, "d", sentence.Optional[sentence.NMEADate]{}) }, false},
		{"date absent with value", func(tb *recorder) {
			CheckDate(tb, "d", sentence.Optional[sentence.NMEADate]{V: sentence.NMEADate{Day: 1}})
		}, true},
		{"enum ok", func(tb *recorder) { CheckEnum(tb, "e", sentence.ValidDataStatus) }, false},
		{"enum zero", func(tb *recorder) { CheckEnum(tb, "e", sentence.Mode(0)) }, false},
		{"enum invalid", func(tb *recorder) { CheckEnum(tb, "e", sentence.Mode(99)) }, true},
		{"coordinate equal", func(tb *recorder) { AssertCoordinate(tb, "c", Some(1.0), Some(1.0+1e-12)) }, false},
		{"coordinate differ", func(tb *recorder) { AssertCoordinate(tb, "c", Some(1.0), Some(1.001)) }, true},
		{"coordinate validity", func(tb *recorder) { AssertCoordinate(tb, "c", Some(0.0), none) }, true},
	}
	for _, c := range checks {
		t.Run(c.name, func(t *testing.T) {
			r := &recorder{TB: t}
			c.fn(r)

			if r.failed != c.fail {
				t.Errorf("expected failure %v but got %v", c.fail, r.failed)
			}
		})
	}
}

package sentence

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/mab-go/nmea/sentence/testhelp"
)

// referenceSentence is a valid GPGGA sentence used as the base for most
// SegmentParser tests. Segment indices:
//
//		[0]=GPGGA  [1]=183730  [2]=3907.356  [3]=N    [4]=12102.482
//		[5]=W      [6]=1       [7]=05        [8]=1.6  [9]=646.4
//	 [10]=M     [11]=-24.1  [12]=M        [13]=(empty)
const referenceSentence = "$GPGGA,183730,3907.356,N,12102.482,W,1,05,1.6,646.4,M,-24.1,M,,*75"

// mustParse returns a SegmentParser that has successfully parsed referenceSentence.
func mustParse(t *testing.T) *SegmentParser {
	t.Helper()
	p := &SegmentParser{}
	if err := p.Parse(referenceSentence); err != nil {
		t.Fatalf("failed to parse reference sentence: %v", err)
	}

	return p
}

type parseTestData struct {
	Title, Sentence, ActualChecksum, AdvertisedChecksum, ErrMsg string
}

func mapParseTestData(title string, input map[string]interface{}) interface{} {
	return parseTestData{
		Title:              title,
		Sentence:           testhelp.EnsureString(input["Sentence"]),
		ActualChecksum:     testhelp.EnsureString(input["ActualChecksum"]),
		AdvertisedChecksum: testhelp.OptString(input["AdvertisedChecksum"]),
		ErrMsg:             testhelp.OptString(input["ErrMsg"]),
	}
}

func sortParseTestData(result []interface{}, i, j int) bool {
	return result[i].(parseTestData).Title < result[j].(parseTestData).Title
}

func TestSegmentParser_Parse_goodData(t *testing.T) {
	for _, data := range testhelp.ReadTestData("good-data", mapParseTestData, sortParseTestData) {
		d := data.(parseTestData)

		t.Run(d.Title, func(t *testing.T) {
			parser := &SegmentParser{}
			err := parser.Parse(d.Sentence) // Unit under test
			if err != nil {
				t.Errorf("segment parsing failed: %v", err)
			}
		})
	}
}

func TestSegmentParser_Parse_invalidChecksums(t *testing.T) {
	for _, data := range testhelp.ReadTestData("bad-invalid-checksums", mapParseTestData, sortParseTestData) {
		d := data.(parseTestData)

		t.Run(d.Title, func(t *testing.T) {
			parser := &SegmentParser{}
			err := parser.Parse(d.Sentence) // Unit under test
			if err == nil {
				t.Error("segment parsing succeeded (but should not have)")
			}

			expectedMsg := fmt.Sprintf(
				"checksum mismatch: calculated checksum value \"%s\" does not match sentence-specified value of \"%s\"",
				d.ActualChecksum,
				d.AdvertisedChecksum)
			if err.Error() != expectedMsg {
				t.Errorf("error message should have been '%v' but was '%v'", expectedMsg, err.Error())
			}
		})
	}
}

func TestSegmentParser_Err(t *testing.T) {
	t.Run("No Error", func(t *testing.T) {
		p := mustParse(t)
		if p.Err() != nil {
			t.Errorf("expected Err() to be nil but was %v", p.Err())
		}
	})

	t.Run("After Failed Accessor", func(t *testing.T) {
		p := mustParse(t)
		p.AsFloat32(99) // out-of-range index sets an error
		if p.Err() == nil {
			t.Error("expected Err() to be non-nil after out-of-range access")
		}
	})
}

func TestSegmentParser_SegmentCount(t *testing.T) {
	p := mustParse(t)
	if n := p.SegmentCount(); n != 15 {
		t.Errorf("SegmentCount() = %d, want 15", n)
	}
}

func TestSegmentParser_AsFloat32(t *testing.T) {
	t.Run("Good Data", func(t *testing.T) {
		p := mustParse(t)
		expected := float32(646.4)
		actual := p.AsFloat32(9)
		if actual != expected {
			t.Errorf("expected %v but was %v", expected, actual)
		}
		if p.Err() != nil {
			t.Errorf("expected no error but got %v", p.Err())
		}
	})

	t.Run("Empty Segment", func(t *testing.T) {
		p := mustParse(t)
		actual := p.AsFloat32(13) // segment [13] is empty
		if actual != 0 {
			t.Errorf("expected 0 for empty segment but was %v", actual)
		}
		if p.Err() != nil {
			t.Errorf("expected no error for empty segment but got %v", p.Err())
		}
	})

	t.Run("Unparsable Value", func(t *testing.T) {
		p := mustParse(t)
		p.segments[2] = "not_a_float"
		actual := p.AsFloat32(2)
		if actual != 0 {
			t.Errorf("expected 0 on parse failure but was %v", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error for unparsable value but got nil")
		}
	})

	t.Run("Out-of-Range Index", func(t *testing.T) {
		p := mustParse(t)
		actual := p.AsFloat32(99)
		if actual != 0 {
			t.Errorf("expected 0 on out-of-range index but was %v", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error for out-of-range index but got nil")
		}
	})

	t.Run("Pre-existing Error", func(t *testing.T) {
		p := mustParse(t)
		p.AsFloat32(99) // sets error
		firstErr := p.Err()
		p.AsFloat32(9) // should exit early, leaving error unchanged
		if !errors.Is(p.Err(), firstErr) {
			t.Errorf("expected error to remain unchanged but it changed to %v", p.Err())
		}
	})
}

func TestSegmentParser_AsFloat64(t *testing.T) {
	t.Run("Good Data", func(t *testing.T) {
		p := mustParse(t)
		expected := 3907.356
		actual := p.AsFloat64(2)
		if actual != expected {
			t.Errorf("expected %v but was %v", expected, actual)
		}
		if p.Err() != nil {
			t.Errorf("expected no error but got %v", p.Err())
		}
	})

	t.Run("Empty Segment", func(t *testing.T) {
		p := mustParse(t)
		actual := p.AsFloat64(13)
		if actual != 0 {
			t.Errorf("expected 0 for empty segment but was %v", actual)
		}
		if p.Err() != nil {
			t.Errorf("expected no error for empty segment but got %v", p.Err())
		}
	})

	t.Run("Unparsable Value", func(t *testing.T) {
		p := mustParse(t)
		p.segments[2] = "not_a_float"
		actual := p.AsFloat64(2)
		if actual != 0 {
			t.Errorf("expected 0 on parse failure but was %v", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error for unparsable value but got nil")
		}
	})

	t.Run("Out-of-Range Index", func(t *testing.T) {
		p := mustParse(t)
		actual := p.AsFloat64(99)
		if actual != 0 {
			t.Errorf("expected 0 on out-of-range index but was %v", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error for out-of-range index but got nil")
		}
	})

	t.Run("Pre-existing Error", func(t *testing.T) {
		p := mustParse(t)
		p.AsFloat64(99)
		firstErr := p.Err()
		p.AsFloat64(2)
		if !errors.Is(p.Err(), firstErr) {
			t.Errorf("expected error to remain unchanged but it changed to %v", p.Err())
		}
	})
}

func TestSegmentParser_AsInt8(t *testing.T) {
	t.Run("Good Data", func(t *testing.T) {
		p := mustParse(t)
		expected := int8(1)
		actual := p.AsInt8(6) // segment [6] = "1"
		if actual != expected {
			t.Errorf("expected %v but was %v", expected, actual)
		}
		if p.Err() != nil {
			t.Errorf("expected no error but got %v", p.Err())
		}
	})

	t.Run("Empty Segment", func(t *testing.T) {
		p := mustParse(t)
		actual := p.AsInt8(13)
		if actual != 0 {
			t.Errorf("expected 0 for empty segment but was %v", actual)
		}
		if p.Err() != nil {
			t.Errorf("expected no error for empty segment but got %v", p.Err())
		}
	})

	t.Run("Unparsable Value", func(t *testing.T) {
		p := mustParse(t)
		p.segments[6] = "not_an_int"
		actual := p.AsInt8(6)
		if actual != 0 {
			t.Errorf("expected 0 on parse failure but was %v", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error for unparsable value but got nil")
		}
	})

	t.Run("Out-of-Range Index", func(t *testing.T) {
		p := mustParse(t)
		actual := p.AsInt8(99)
		if actual != 0 {
			t.Errorf("expected 0 on out-of-range index but was %v", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error for out-of-range index but got nil")
		}
	})

	t.Run("Pre-existing Error", func(t *testing.T) {
		p := mustParse(t)
		p.AsInt8(99)
		firstErr := p.Err()
		p.AsInt8(6)
		if !errors.Is(p.Err(), firstErr) {
			t.Errorf("expected error to remain unchanged but it changed to %v", p.Err())
		}
	})
}

func TestSegmentParser_AsInt8InRange(t *testing.T) {
	t.Run("Good Data In Range", func(t *testing.T) {
		p := mustParse(t)
		expected := int8(1)
		actual := p.AsInt8InRange(6, 0, 9) // segment [6] = "1", range [0,9]
		if actual != expected {
			t.Errorf("expected %v but was %v", expected, actual)
		}
		if p.Err() != nil {
			t.Errorf("expected no error but got %v", p.Err())
		}
	})

	t.Run("Value Below Range", func(t *testing.T) {
		p := mustParse(t)
		actual := p.AsInt8InRange(6, 5, 9) // "1" is below lower bound 5
		if actual != 0 {
			t.Errorf("expected 0 when below range but was %v", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error when value is below range but got nil")
		}
	})

	t.Run("Value Above Range", func(t *testing.T) {
		p := mustParse(t)
		actual := p.AsInt8InRange(6, 0, 0) // "1" is above upper bound 0
		if actual != 0 {
			t.Errorf("expected 0 when above range but was %v", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error when value is above range but got nil")
		}
	})
}

func TestSegmentParser_AsInt8InRange_errors(t *testing.T) {
	t.Run("Out-of-Range Index", func(t *testing.T) {
		p := mustParse(t)
		actual := p.AsInt8InRange(99, 0, 9)
		if actual != 0 {
			t.Errorf("expected 0 on out-of-range index but was %v", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error for out-of-range index but got nil")
		}
	})

	t.Run("Unparsable Value", func(t *testing.T) {
		p := mustParse(t)
		p.segments[6] = "not_an_int"
		actual := p.AsInt8InRange(6, 0, 9)
		if actual != 0 {
			t.Errorf("expected 0 on unparsable value but was %v", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error for unparsable value but got nil")
		}
	})

	t.Run("Pre-existing Error", func(t *testing.T) {
		p := mustParse(t)
		p.AsInt8InRange(99, 0, 9)
		firstErr := p.Err()
		p.AsInt8InRange(6, 0, 9)
		if !errors.Is(p.Err(), firstErr) {
			t.Errorf("expected error to remain unchanged but it changed to %v", p.Err())
		}
	})
}

func TestSegmentParser_AsInt16(t *testing.T) {
	t.Run("Good Data", func(t *testing.T) {
		p := mustParse(t)
		actual := p.AsInt16(7) // segment [7] = "05"
		if actual != 5 {
			t.Errorf("expected 5 but was %v", actual)
		}
		if p.Err() != nil {
			t.Errorf("expected no error but got %v", p.Err())
		}
	})

	t.Run("Empty Segment", func(t *testing.T) {
		p := mustParse(t)
		actual := p.AsInt16(13)
		if actual != 0 {
			t.Errorf("expected 0 for empty segment but was %v", actual)
		}
		if p.Err() != nil {
			t.Errorf("expected no error for empty segment but got %v", p.Err())
		}
	})

	t.Run("Unparsable Value", func(t *testing.T) {
		p := mustParse(t)
		p.segments[7] = "not_an_int"
		actual := p.AsInt16(7)
		if actual != 0 {
			t.Errorf("expected 0 on parse failure but was %v", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error for unparsable value but got nil")
		}
	})

	t.Run("Out-of-Range Index", func(t *testing.T) {
		p := mustParse(t)
		actual := p.AsInt16(99)
		if actual != 0 {
			t.Errorf("expected 0 on out-of-range index but was %v", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error for out-of-range index but got nil")
		}
	})

	t.Run("Pre-existing Error", func(t *testing.T) {
		p := mustParse(t)
		p.AsInt16(99)
		firstErr := p.Err()
		p.AsInt16(7)
		if !errors.Is(p.Err(), firstErr) {
			t.Errorf("expected error to remain unchanged but it changed to %v", p.Err())
		}
	})
}

func TestSegmentParser_AsInt32(t *testing.T) {
	t.Run("Good Data", func(t *testing.T) {
		p := mustParse(t)
		expected := int32(183730)
		actual := p.AsInt32(1) // segment [1] = "183730"
		if actual != expected {
			t.Errorf("expected %v but was %v", expected, actual)
		}
		if p.Err() != nil {
			t.Errorf("expected no error but got %v", p.Err())
		}
	})

	t.Run("Empty Segment", func(t *testing.T) {
		p := mustParse(t)
		actual := p.AsInt32(13)
		if actual != 0 {
			t.Errorf("expected 0 for empty segment but was %v", actual)
		}
		if p.Err() != nil {
			t.Errorf("expected no error for empty segment but got %v", p.Err())
		}
	})

	t.Run("Unparsable Value", func(t *testing.T) {
		p := mustParse(t)
		p.segments[1] = "not_an_int"
		actual := p.AsInt32(1)
		if actual != 0 {
			t.Errorf("expected 0 on parse failure but was %v", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error for unparsable value but got nil")
		}
	})

	t.Run("Out-of-Range Index", func(t *testing.T) {
		p := mustParse(t)
		actual := p.AsInt32(99)
		if actual != 0 {
			t.Errorf("expected 0 on out-of-range index but was %v", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error for out-of-range index but got nil")
		}
	})

	t.Run("Pre-existing Error", func(t *testing.T) {
		p := mustParse(t)
		p.AsInt32(99)
		firstErr := p.Err()
		p.AsInt32(1)
		if !errors.Is(p.Err(), firstErr) {
			t.Errorf("expected error to remain unchanged but it changed to %v", p.Err())
		}
	})
}

func TestSegmentParser_AsString(t *testing.T) {
	t.Run("Good Data", func(t *testing.T) {
		p := mustParse(t)
		expected := "GPGGA"
		actual := p.AsString(0)
		if actual != expected {
			t.Errorf("expected %q but was %q", expected, actual)
		}
		if p.Err() != nil {
			t.Errorf("expected no error but got %v", p.Err())
		}
	})

	t.Run("Empty Segment", func(t *testing.T) {
		p := mustParse(t)
		actual := p.AsString(13)
		if actual != "" {
			t.Errorf("expected empty string for empty segment but was %q", actual)
		}
		if p.Err() != nil {
			t.Errorf("expected no error for empty segment but got %v", p.Err())
		}
	})

	t.Run("Out-of-Range Index", func(t *testing.T) {
		p := mustParse(t)
		actual := p.AsString(99)
		if actual != "" {
			t.Errorf("expected empty string on out-of-range index but was %q", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error for out-of-range index but got nil")
		}
	})

	t.Run("Pre-existing Error", func(t *testing.T) {
		p := mustParse(t)
		p.AsString(99)
		firstErr := p.Err()
		p.AsString(0)
		if !errors.Is(p.Err(), firstErr) {
			t.Errorf("expected error to remain unchanged but it changed to %v", p.Err())
		}
	})
}

func TestSegmentParser_RequireString(t *testing.T) {
	t.Run("Match", func(t *testing.T) {
		p := mustParse(t)
		actual := p.RequireString(0, "GPGGA")
		if actual != "GPGGA" {
			t.Errorf("expected %q but was %q", "GPGGA", actual)
		}
		if p.Err() != nil {
			t.Errorf("expected no error but got %v", p.Err())
		}
	})

	t.Run("Case-Insensitive Match", func(t *testing.T) {
		p := mustParse(t)
		actual := p.RequireString(0, "gpgga")
		if actual != "GPGGA" {
			t.Errorf("expected %q but was %q", "GPGGA", actual)
		}
		if p.Err() != nil {
			t.Errorf("expected no error on case-insensitive match but got %v", p.Err())
		}
	})

	t.Run("Mismatch", func(t *testing.T) {
		p := mustParse(t)
		actual := p.RequireString(0, "GPGLL")
		if actual != "" {
			t.Errorf("expected empty string on mismatch but was %q", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error on mismatch but got nil")
		}
	})

	t.Run("Out-of-Range Index", func(t *testing.T) {
		p := mustParse(t)
		actual := p.RequireString(99, "GPGGA")
		if actual != "" {
			t.Errorf("expected empty string on out-of-range index but was %q", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error for out-of-range index but got nil")
		}
	})

	t.Run("Pre-existing Error", func(t *testing.T) {
		p := mustParse(t)
		p.RequireString(99, "GPGGA")
		firstErr := p.Err()
		p.RequireString(0, "GPGGA")
		if !errors.Is(p.Err(), firstErr) {
			t.Errorf("expected error to remain unchanged but it changed to %v", p.Err())
		}
	})
}

func TestSegmentParser_RequireStrings(t *testing.T) {
	t.Run("Match", func(t *testing.T) {
		p := mustParse(t)
		actual := p.RequireStrings(0, []string{"GPGLL", "GPGGA", "GPRMC"})
		if actual != "GPGGA" {
			t.Errorf("expected %q but was %q", "GPGGA", actual)
		}
		if p.Err() != nil {
			t.Errorf("expected no error but got %v", p.Err())
		}
	})

	t.Run("Case-Insensitive Match", func(t *testing.T) {
		p := mustParse(t)
		actual := p.RequireStrings(0, []string{"gpgga"})
		if actual != "GPGGA" {
			t.Errorf("expected %q but was %q", "GPGGA", actual)
		}
		if p.Err() != nil {
			t.Errorf("expected no error on case-insensitive match but got %v", p.Err())
		}
	})

	t.Run("No Match", func(t *testing.T) {
		p := mustParse(t)
		actual := p.RequireStrings(0, []string{"GPGLL", "GPRMC"})
		if actual != "" {
			t.Errorf("expected empty string when no match but was %q", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error when no match but got nil")
		}
	})

	t.Run("Out-of-Range Index", func(t *testing.T) {
		p := mustParse(t)
		actual := p.RequireStrings(99, []string{"GPGGA"})
		if actual != "" {
			t.Errorf("expected empty string on out-of-range index but was %q", actual)
		}
		if p.Err() == nil {
			t.Error("expected an error for out-of-range index but got nil")
		}
	})

	t.Run("Pre-existing Error", func(t *testing.T) {
		p := mustParse(t)
		p.RequireStrings(99, []string{"GPGGA"})
		firstErr := p.Err()
		p.RequireStrings(0, []string{"GPGGA"})
		if !errors.Is(p.Err(), firstErr) {
			t.Errorf("expected error to remain unchanged but it changed to %v", p.Err())
		}
	})
}

func TestSegmentParser_Parse_recordsError(t *testing.T) {
	p := &SegmentParser{}
	err := p.Parse("$GPGGA*00")
	if !errors.Is(err, ErrChecksumMismatch) {
		t.Fatalf("expected a checksum mismatch but got %v", err)
	}
	if !errors.Is(p.Err(), err) {
		t.Errorf("Err() should report the Parse error but was %v", p.Err())
	}
	if p.AsString(0) != "" || !errors.Is(p.Err(), err) {
		t.Errorf("accessors should no-op after a failed Parse, but Err() is now %v", p.Err())
	}
}

func TestSegmentParser_Parse_resetsState(t *testing.T) {
	p := mustParse(t)
	p.AsInt8(2) // "3907.356" is not an int8, so this records an error
	if p.Err() == nil {
		t.Fatal("expected an error to be recorded")
	}

	if err := p.Parse("$GPXXX,5*56"); err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if p.Err() != nil {
		t.Errorf("Parse should clear a previously recorded error but Err() is %v", p.Err())
	}
	if v := p.AsInt8(1); v != 5 || p.Err() != nil {
		t.Errorf("expected 5 with no error but got %v, %v", v, p.Err())
	}
	if n := p.SegmentCount(); n != 2 {
		t.Errorf("expected SegmentCount() 2 but was %d", n)
	}
}

func TestSegmentParser_Parse_lineTerminator(t *testing.T) {
	p := &SegmentParser{}
	if err := p.Parse(referenceSentence + "\r\n"); err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if n := p.SegmentCount(); n != 15 {
		t.Errorf("expected SegmentCount() 15 but was %d", n)
	}
	if s := p.AsString(14); s != "" {
		t.Errorf("the terminator should not be part of the last segment, but it was %q", s)
	}
}

func TestSegmentParser_indexBounds(t *testing.T) {
	accessors := map[string]func(p *SegmentParser, i int8){
		"AsFloat32":            func(p *SegmentParser, i int8) { p.AsFloat32(i) },
		"AsFloat64":            func(p *SegmentParser, i int8) { p.AsFloat64(i) },
		"AsInt8":               func(p *SegmentParser, i int8) { p.AsInt8(i) },
		"AsInt8InRange":        func(p *SegmentParser, i int8) { p.AsInt8InRange(i, 0, 9) },
		"AsInt16":              func(p *SegmentParser, i int8) { p.AsInt16(i) },
		"AsInt32":              func(p *SegmentParser, i int8) { p.AsInt32(i) },
		"AsNMEATime":           func(p *SegmentParser, i int8) { p.AsNMEATime(i) },
		"AsString":             func(p *SegmentParser, i int8) { p.AsString(i) },
		"RequireString":        func(p *SegmentParser, i int8) { p.RequireString(i, "M") },
		"RequireStringOrEmpty": func(p *SegmentParser, i int8) { p.RequireStringOrEmpty(i, "M") },
		"RequireStrings":       func(p *SegmentParser, i int8) { p.RequireStrings(i, []string{"M"}) },
		"AsEnum":               func(p *SegmentParser, i int8) { AsEnum(p, i, "a testEnum", parseTestEnum) },
	}
	for name, access := range accessors {
		for _, i := range []int8{-1, -128, 15, 127} {
			t.Run(fmt.Sprintf("%s(%d)", name, i), func(t *testing.T) {
				p := mustParse(t)
				access(p, i) // must not panic
				var pe *ParsingError
				if !errors.As(p.Err(), &pe) || pe.Segment != i {
					t.Errorf("expected a *ParsingError for segment [%d] but got %v", i, p.Err())
				}
			})
		}
	}
}

func TestSegmentParser_manySegments(t *testing.T) {
	// More than 127 segments must not overflow the int8 index arithmetic.
	body := "GPXXX" + strings.Repeat(",7", 200)
	p := &SegmentParser{}
	if err := p.Parse(fmt.Sprintf("$%s*%02X", body, xorBytes(body))); err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if v := p.AsInt8(127); v != 7 || p.Err() != nil {
		t.Errorf("expected 7 with no error but got %v, %v", v, p.Err())
	}
}

func TestSegmentParser_zeroValue(t *testing.T) {
	p := &SegmentParser{} // Parse never called
	if s := p.AsString(0); s != "" || p.Err() == nil {
		t.Errorf("expected \"\" and an error but got %q, %v", s, p.Err())
	}
}

func TestSegmentParser_strictDecimals(t *testing.T) {
	good := map[string]float64{"-24.1": -24.1, "+1.5": 1.5, "07618.550": 7618.55, "01.": 1, ".5": 0.5, "0": 0}
	for seg, expected := range good {
		t.Run(seg, func(t *testing.T) {
			p := mustParse(t)
			p.segments[2] = seg
			if v := p.AsFloat64(2); v != expected || p.Err() != nil {
				t.Errorf("expected %v with no error but got %v, %v", expected, v, p.Err())
			}
		})
	}

	bad := []string{"NaN", "nan", "Inf", "+Inf", "-infinity", "0x1p4", "1e5", "1E-3", "1_000", "-", "+", ".", "1.2.3", " 1", "1 ", "--1"}
	for _, seg := range bad {
		t.Run(seg, func(t *testing.T) {
			for _, bits := range []int{32, 64} {
				p := mustParse(t)
				p.segments[2] = seg
				if bits == 32 {
					p.AsFloat32(2)
				} else {
					p.AsFloat64(2)
				}
				expected := fmt.Sprintf("sentence segment [2] must be parsable as a float%d but was %q", bits, seg)
				if p.Err() == nil || p.Err().Error() != expected {
					t.Errorf("expected error %q but got %v", expected, p.Err())
				}
			}
		})
	}
}

func TestSegmentParser_outOfRangeNumbers(t *testing.T) {
	tests := map[string]func(p *SegmentParser){
		"AsInt8(200)":     func(p *SegmentParser) { p.segments[2] = "200"; p.AsInt8(2) },
		"AsInt16(40000)":  func(p *SegmentParser) { p.segments[2] = "40000"; p.AsInt16(2) },
		"AsInt32(3e9)":    func(p *SegmentParser) { p.segments[2] = "3000000000"; p.AsInt32(2) },
		"AsFloat32(1e39)": func(p *SegmentParser) { p.segments[2] = "1" + strings.Repeat("0", 39); p.AsFloat32(2) },
	}
	for name, run := range tests {
		t.Run(name, func(t *testing.T) {
			p := mustParse(t)
			run(p)
			if !errors.Is(p.Err(), strconv.ErrRange) {
				t.Errorf("expected an error wrapping strconv.ErrRange but got %v", p.Err())
			}
		})
	}

	p := mustParse(t)
	p.segments[2] = "bad"
	p.AsInt8(2)
	if errors.Is(p.Err(), strconv.ErrRange) {
		t.Error("a syntax error should not wrap strconv.ErrRange")
	}
}

func TestSegmentParser_AsInt8InRange_emptySegment(t *testing.T) {
	p := mustParse(t)
	if v := p.AsInt8InRange(13, 1, 9); v != 0 || p.Err() != nil { // segment [13] is empty
		t.Errorf("expected 0 with no error but got %v, %v", v, p.Err())
	}
}

func TestSegmentParser_RequireType(t *testing.T) {
	p := mustParse(t)
	p.RequireType("gpgga")
	if p.Err() != nil {
		t.Errorf("expected no error but got %v", p.Err())
	}

	p.RequireType("GPGLL")
	expected := "sentence segment [0] must be \"GPGLL\" (case insensitive) but was \"GPGGA\": unexpected sentence type"
	if !errors.Is(p.Err(), ErrUnexpectedType) || p.Err().Error() != expected {
		t.Errorf("expected error %q wrapping ErrUnexpectedType but got %v", expected, p.Err())
	}

	firstErr := p.Err()
	p.RequireType("GPRMC")
	if !errors.Is(p.Err(), firstErr) {
		t.Errorf("expected error to remain unchanged but it changed to %v", p.Err())
	}
}

func TestSegmentParser_RequireStringOrEmpty(t *testing.T) {
	p := mustParse(t)
	if s := p.RequireStringOrEmpty(10, "m"); s != "M" || p.Err() != nil {
		t.Errorf("expected \"M\" with no error but got %q, %v", s, p.Err())
	}
	if s := p.RequireStringOrEmpty(13, "M"); s != "" || p.Err() != nil { // segment [13] is empty
		t.Errorf("expected \"\" with no error but got %q, %v", s, p.Err())
	}
	if s := p.RequireStringOrEmpty(3, "M"); s != "" || p.Err() == nil { // segment [3] is "N"
		t.Errorf("expected \"\" and an error but got %q, %v", s, p.Err())
	}

	// By contrast, RequireString rejects an empty segment.
	p = mustParse(t)
	if p.RequireString(13, "M"); p.Err() == nil {
		t.Error("RequireString should reject an empty segment")
	}
}

type testEnum int

func parseTestEnum(s string) (testEnum, error) {
	if s == "N" {
		return 1, nil
	}

	return 0, errors.New("not a testEnum")
}

func TestAsEnum_goodData(t *testing.T) {
	p := mustParse(t)
	if v := AsEnum(p, 3, "a testEnum", parseTestEnum); v != 1 || p.Err() != nil {
		t.Errorf("expected 1 with no error but got %v, %v", v, p.Err())
	}
}

func TestAsEnum_emptySegment(t *testing.T) {
	p := mustParse(t)
	if v := AsEnum(p, 13, "a testEnum", parseTestEnum); v != 0 || p.Err() != nil {
		t.Errorf("expected 0 with no error but got %v, %v", v, p.Err())
	}
}

func TestAsEnum_unparsableValue(t *testing.T) {
	p := mustParse(t)
	v := AsEnum(p, 5, "a testEnum", parseTestEnum) // segment [5] is "W"
	expected := "sentence segment [5] must be parsable as a testEnum but was \"W\""
	if v != 0 || p.Err() == nil || p.Err().Error() != expected {
		t.Errorf("expected 0 and error %q but got %v, %v", expected, v, p.Err())
	}
}

func TestAsEnum_preExistingError(t *testing.T) {
	p := mustParse(t)
	p.AsFloat32(99)
	firstErr := p.Err()
	if v := AsEnum(p, 3, "a testEnum", parseTestEnum); v != 0 || !errors.Is(p.Err(), firstErr) {
		t.Errorf("expected 0 and the original error but got %v, %v", v, p.Err())
	}
}

func TestAsEnum_firstErrorWins(t *testing.T) {
	p := mustParse(t)
	AsEnum(p, 5, "a testEnum", parseTestEnum) // fails at [5]
	p.AsInt8(2)                               // would fail at [2]
	AsEnum(p, 1, "a testEnum", parseTestEnum) // would fail at [1]
	var pe *ParsingError
	if !errors.As(p.Err(), &pe) || pe.Segment != 5 {
		t.Errorf("expected the first error (segment [5]) but got %v", p.Err())
	}
}

func xorBytes(s string) byte {
	var x byte
	for i := range len(s) {
		x ^= s[i]
	}

	return x
}

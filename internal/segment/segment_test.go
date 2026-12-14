package segment

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/mab-go/nmea/sentence"
)

// referenceSentence is a valid GGA sentence used as the base for most tests. Segment indices:
//
//	 [0]=GPGGA  [1]=183730  [2]=3907.356  [3]=N    [4]=12102.482
//	 [5]=W      [6]=1       [7]=05        [8]=1.6  [9]=646.4
//	[10]=M     [11]=-24.1  [12]=M        [13]=     [14]=
const referenceSentence = "$GPGGA,183730,3907.356,N,12102.482,W,1,05,1.6,646.4,M,-24.1,M,,*75"

// mustParse returns a Parser that has parsed referenceSentence with segments replaced by
// overrides (index -> value); the checksum is not re-verified for overridden segments.
func mustParse(t *testing.T, overrides map[int]string) *Parser {
	t.Helper()

	p := &Parser{}
	if err := p.Parse(referenceSentence); err != nil {
		t.Fatalf("failed to parse reference sentence: %v", err)
	}

	for i, v := range overrides {
		p.segments[i] = v
	}

	return p
}

// withChecksum returns "$" + body + "*" + the checksum of body.
func withChecksum(body string) string {
	var x byte
	for i := range len(body) {
		x ^= body[i]
	}

	return fmt.Sprintf("$%s*%02X", body, x)
}

// assertError fails t unless p recorded a *sentence.ParsingError for segment seg with message msg
// (or, if msg is "", any message).
func assertError(t *testing.T, p *Parser, seg int, msg string) {
	t.Helper()

	var pe *sentence.ParsingError
	if !errors.As(p.Err(), &pe) {
		t.Fatalf("expected a *sentence.ParsingError for segment [%d] but got %v", seg, p.Err())
	}

	if pe.Segment != seg {
		t.Errorf("expected the error for segment [%d] but got %v", seg, p.Err())
	}

	if msg != "" && p.Err().Error() != msg {
		t.Errorf("expected error %q but got %q", msg, p.Err().Error())
	}
}

// assertNoError fails t if p recorded an error.
func assertNoError(t *testing.T, p *Parser) {
	t.Helper()

	if p.Err() != nil {
		t.Errorf("expected no error but got %v", p.Err())
	}
}

func some[T any](v T) sentence.Optional[T] {
	return sentence.Optional[T]{V: v, Valid: true}
}

// --- Parse -------------------------------------------------------------------

func TestParser_Parse(t *testing.T) {
	p := &Parser{}
	if err := p.Parse(referenceSentence + "\r\n"); err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if n := p.SegmentCount(); n != 15 {
		t.Errorf("expected 15 segments but got %d", n)
	}

	if s := p.Raw(14); s != "" {
		t.Errorf("the line terminator should not be part of the last segment, but it was %q", s)
	}

	assertNoError(t, p)
}

func TestParser_Parse_recordsError(t *testing.T) {
	p := &Parser{}

	err := p.Parse("$GPGGA*00")
	if !errors.Is(err, sentence.ErrChecksumMismatch) {
		t.Fatalf("expected a checksum mismatch but got %v", err)
	}

	if !errors.Is(p.Err(), err) {
		t.Errorf("Err() should report the Parse error but was %v", p.Err())
	}

	if p.Raw(0) != "" || !errors.Is(p.Err(), err) {
		t.Errorf("accessors should no-op after a failed Parse, but Err() is now %v", p.Err())
	}
}

func TestParser_Parse_resetsState(t *testing.T) {
	p := mustParse(t, nil)
	p.OptionalInt(2, 0, 9) // "3907.356" is not an integer, so this records an error

	if p.Err() == nil {
		t.Fatal("expected an error to be recorded")
	}

	if err := p.Parse(withChecksum("GPXXX,5")); err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	assertNoError(t, p)

	if v := p.OptionalInt(1, 0, 9); v != some(5) {
		t.Errorf("expected 5 but got %+v", v)
	}

	if n := p.SegmentCount(); n != 2 {
		t.Errorf("expected 2 segments but got %d", n)
	}
}

func TestParser_zeroValue(t *testing.T) {
	p := &Parser{} // Parse never called
	if s := p.Raw(0); s != "" {
		t.Errorf("expected \"\" but got %q", s)
	}

	assertError(t, p, 0, "sentence segment [0] is missing (the sentence has 0 segments)")
}

func TestParser_manySegments(t *testing.T) {
	p := &Parser{}
	if err := p.Parse(withChecksum("GPXXX" + strings.Repeat(",7", 200))); err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if v := p.OptionalInt(200, 0, 9); v != some(7) {
		t.Errorf("expected 7 but got %+v", v)
	}

	assertNoError(t, p)
}

// --- Address -----------------------------------------------------------------

func TestParser_Address(t *testing.T) {
	good := map[string]string{"GPGGA": "GP", "GNGGA": "GN", "gngga": "GN", "BDGGA": "BD", "gPgGa": "GP"}
	for seg, talker := range good {
		t.Run(seg, func(t *testing.T) {
			p := mustParse(t, map[int]string{0: seg})
			if actual := p.Address("GGA"); actual != talker {
				t.Errorf("expected talker %q but got %q", talker, actual)
			}

			assertNoError(t, p)
		})
	}

	bad := []string{"GPGLL", "PGGAX", "pxgga", "G1GGA", "GPGGAX", "GPGG", "", "$PGGA", "GP GA"}
	for _, seg := range bad {
		t.Run(fmt.Sprintf("%q", seg), func(t *testing.T) {
			p := mustParse(t, map[int]string{0: seg})
			if actual := p.Address("GGA"); actual != "" {
				t.Errorf("expected \"\" but got %q", actual)
			}

			msg := fmt.Sprintf("sentence segment [0] must be \"??GGA\" (any talker, case insensitive) but was %q: "+
				"unexpected sentence type", seg)
			assertError(t, p, 0, msg)

			if !errors.Is(p.Err(), sentence.ErrUnexpectedType) {
				t.Errorf("the error should wrap ErrUnexpectedType but was %v", p.Err())
			}
		})
	}
}

func TestParser_Address_encapsulation(t *testing.T) {
	var p Parser
	if err := p.Parse("!" + withChecksum("GPGGA,123519")[1:]); err != nil {
		t.Fatalf("an encapsulation sentence should be framed correctly but got %v", err)
	}

	if actual := p.Address("GGA"); actual != "" {
		t.Errorf("expected \"\" but got %q", actual)
	}

	assertError(t, &p, 0, "sentence segment [0] must be \"??GGA\" after \"$\" but was \"GPGGA\" after \"!\" "+
		"(an encapsulation sentence): unexpected sentence type")

	if !errors.Is(p.Err(), sentence.ErrUnexpectedType) {
		t.Errorf("the error should wrap ErrUnexpectedType but was %v", p.Err())
	}

	if err := p.Parse(withChecksum("GPGGA,123519")); err != nil || p.Address("GGA") != "GP" {
		t.Errorf("Parse should reset the start delimiter, but got %v", p.Err())
	}
}

func TestIsAddress(t *testing.T) {
	tests := map[string]bool{
		"GPGGA": true, "gngll": true, "BDGSV": true,
		"PGRME": false, "pubx0": false, "GPGG": false, "GPGGAA": false, "G1GGA": false, "GP@GA": false, "": false,
	}
	for s, expected := range tests {
		if actual := IsAddress(s); actual != expected {
			t.Errorf("IsAddress(%q) should be %v but was %v", s, expected, actual)
		}
	}
}

// --- Numbers -----------------------------------------------------------------

func TestParser_OptionalFloat(t *testing.T) {
	inf := math.Inf(1)
	good := map[string]sentence.Optional[float64]{
		"646.4": some(646.4), "-24.1": some(-24.1), "+1.5": some(1.5), "01.": some(1.0), ".5": some(0.5),
		"0": some(0.0), "0.0": some(0.0), "": {},
	}
	for seg, expected := range good {
		t.Run(seg, func(t *testing.T) {
			p := mustParse(t, map[int]string{9: seg})
			if v := p.OptionalFloat(9, -inf, inf); v != expected {
				t.Errorf("expected %+v but got %+v", expected, v)
			}

			assertNoError(t, p)
		})
	}

	bad := []string{"NaN", "nan", "Inf", "+Inf", "-infinity", "0x1p4", "1e5", "1E-3", "1_000", "-", "+", ".", "1.2.3",
		" 1", "1 ", "--1"}
	for _, seg := range bad {
		t.Run(seg, func(t *testing.T) {
			p := mustParse(t, map[int]string{9: seg})
			if v := p.OptionalFloat(9, -inf, inf); v.Valid {
				t.Errorf("expected an absent value but got %+v", v)
			}

			assertError(t, p, 9, fmt.Sprintf("sentence segment [9] must be a decimal number but was %q", seg))
		})
	}
}

func TestParser_OptionalFloat_range(t *testing.T) {
	inf := math.Inf(1)
	tests := []struct {
		seg    string
		lo, hi float64
		errMsg string // "" if the value is in range
	}{
		{seg: "0", lo: 0, hi: inf},
		{seg: "-0.1", lo: 0, hi: inf, errMsg: "must be at least 0 but was \"-0.1\""},
		{seg: "360", lo: 0, hi: 360},
		{seg: "360.1", lo: 0, hi: 360, errMsg: "must be within [0, 360] but was \"360.1\""},
		{seg: "-5", lo: -inf, hi: -1},
		{seg: "5", lo: -inf, hi: -1, errMsg: "must be at most -1 but was \"5\""},
		{seg: "1" + strings.Repeat("0", 400), lo: -inf, hi: inf, errMsg: "must be a decimal number but was \"1" +
			strings.Repeat("0", 400) + "\": value out of range"},
	}
	for _, tt := range tests {
		t.Run(tt.seg, func(t *testing.T) {
			p := mustParse(t, map[int]string{9: tt.seg})
			v := p.OptionalFloat(9, tt.lo, tt.hi)

			if tt.errMsg == "" {
				assertNoError(t, p)

				if !v.Valid {
					t.Errorf("expected a valid value but got %+v", v)
				}

				return
			}

			assertError(t, p, 9, "sentence segment [9] "+tt.errMsg)

			if v.Valid {
				t.Errorf("expected an absent value but got %+v", v)
			}
		})
	}

	p := mustParse(t, map[int]string{9: "1" + strings.Repeat("0", 400)})
	p.OptionalFloat(9, -inf, inf)

	if !errors.Is(p.Err(), strconv.ErrRange) {
		t.Errorf("an out-of-range number should wrap strconv.ErrRange but got %v", p.Err())
	}
}

func TestParser_Measure(t *testing.T) {
	inf := math.Inf(1)
	for _, unit := range []string{"M", "m", ""} {
		p := mustParse(t, map[int]string{10: unit})
		if v := p.Measure(9, 10, "M", -inf, inf); v != some(646.4) {
			t.Errorf("unit %q: expected 646.4 but got %+v", unit, v)
		}

		assertNoError(t, p)
	}

	p := mustParse(t, map[int]string{10: "F"})
	p.Measure(9, 10, "M", -inf, inf)
	assertError(t, p, 10, "sentence segment [10] must be \"M\" or empty but was \"F\"")

	p = mustParse(t, map[int]string{9: "bad", 10: "F"}) // the value's error comes first
	p.Measure(9, 10, "M", -inf, inf)
	assertError(t, p, 9, "")
}

func TestParser_OptionalInt(t *testing.T) {
	good := map[string]sentence.Optional[int]{"05": some(5), "0": some(0), "+3": some(3), "-3": some(-3), "": {}}
	for seg, expected := range good {
		t.Run(seg, func(t *testing.T) {
			p := mustParse(t, map[int]string{7: seg})
			if v := p.OptionalInt(7, math.MinInt, math.MaxInt); v != expected {
				t.Errorf("expected %+v but got %+v", expected, v)
			}

			assertNoError(t, p)
		})
	}

	bad := map[string]string{
		"bad":                  "must be an integer but was \"bad\"",
		"1.5":                  "must be an integer but was \"1.5\"",
		"1_0":                  "must be an integer but was \"1_0\"",
		" 1":                   "must be an integer but was \" 1\"", //nolint:gocritic // the space is the point
		"0x10":                 "must be an integer but was \"0x10\"",
		"99999999999999999999": "must be an integer but was \"99999999999999999999\": value out of range",
	}
	for seg, msg := range bad {
		t.Run(seg, func(t *testing.T) {
			p := mustParse(t, map[int]string{7: seg})
			if v := p.OptionalInt(7, math.MinInt, math.MaxInt); v.Valid {
				t.Errorf("expected an absent value but got %+v", v)
			}

			assertError(t, p, 7, "sentence segment [7] "+msg)
		})
	}
}

func TestParser_OptionalInt_range(t *testing.T) {
	tests := []struct {
		seg    string
		lo, hi int
		errMsg string
	}{
		{seg: "0", lo: 0, hi: math.MaxInt},
		{seg: "-1", lo: 0, hi: math.MaxInt, errMsg: "must be at least 0 but was \"-1\""},
		{seg: "1023", lo: 0, hi: 1023},
		{seg: "1024", lo: 0, hi: 1023, errMsg: "must be within [0, 1023] but was \"1024\""},
		{seg: "5", lo: math.MinInt, hi: 4, errMsg: "must be at most 4 but was \"5\""},
	}
	for _, tt := range tests {
		t.Run(tt.seg, func(t *testing.T) {
			p := mustParse(t, map[int]string{7: tt.seg})
			v := p.OptionalInt(7, tt.lo, tt.hi)

			if tt.errMsg == "" {
				assertNoError(t, p)

				if !v.Valid {
					t.Errorf("expected a valid value but got %+v", v)
				}

				return
			}

			assertError(t, p, 7, "sentence segment [7] "+tt.errMsg)
		})
	}
}

func TestParser_RequiredInt(t *testing.T) {
	p := mustParse(t, nil)
	if v := p.RequiredInt(7, 0, 99); v != 5 {
		t.Errorf("expected 5 but got %d", v)
	}

	assertNoError(t, p)

	p = mustParse(t, nil)
	if v := p.RequiredInt(13, 0, 99); v != 0 { // segment [13] is empty
		t.Errorf("expected 0 but got %d", v)
	}

	assertError(t, p, 13, "sentence segment [13] must not be empty")

	p = mustParse(t, nil)
	p.RequiredInt(99, 0, 99)
	assertError(t, p, 99, "")
}

func TestParser_OptionalHexDigit(t *testing.T) {
	good := map[string]sentence.Optional[int]{"0": some(0), "7": some(7), "a": some(10), "F": some(15), "": {}}
	for seg, expected := range good {
		p := mustParse(t, map[int]string{7: seg})
		if v := p.OptionalHexDigit(7, 0, 15); v != expected {
			t.Errorf("%q: expected %+v but got %+v", seg, expected, v)
		}

		assertNoError(t, p)
	}

	bad := map[string]string{
		"10": "must be a hexadecimal digit but was \"10\"",
		"G":  "must be a hexadecimal digit but was \"G\"",
		"-1": "must be a hexadecimal digit but was \"-1\"",
		"+1": "must be a hexadecimal digit but was \"+1\"",
		"0":  "must be within [1, 15] but was \"0\"",
	}
	for seg, msg := range bad {
		p := mustParse(t, map[int]string{7: seg})
		if v := p.OptionalHexDigit(7, 1, 15); v.Valid {
			t.Errorf("%q: expected an absent value but got %+v", seg, v)
		}

		assertError(t, p, 7, "sentence segment [7] "+msg)
	}
}

func TestParser_negativeZero(t *testing.T) {
	inf := math.Inf(1)
	tests := map[string]func(p *Parser) sentence.Optional[float64]{
		"-0.0 decimal":  func(p *Parser) sentence.Optional[float64] { return p.OptionalFloat(9, -inf, inf) },
		"0 with W":      func(p *Parser) sentence.Optional[float64] { return p.Signed(9, 10, "E", "W") },
		"0000 with S":   func(p *Parser) sentence.Optional[float64] { return p.Latitude(9, 10) },
		"-0 of Measure": func(p *Parser) sentence.Optional[float64] { return p.Measure(9, 12, "M", 0, inf) },
	}
	segs := map[string][2]string{
		"-0.0 decimal": {"-0.0", ""}, "0 with W": {"0", "W"}, "0000 with S": {"0000.000", "S"}, "-0 of Measure": {"-0", ""},
	}

	for name, read := range tests {
		p := mustParse(t, map[int]string{9: segs[name][0], 10: segs[name][1]})
		v := read(p)
		assertNoError(t, p)

		if !v.Valid || v.V != 0 || math.Signbit(v.V) {
			t.Errorf("%s: expected +0 but got %+v (sign bit %v)", name, v, math.Signbit(v.V))
		}
	}
}

// --- Times and dates ---------------------------------------------------------

func TestParser_OptionalTime(t *testing.T) {
	p := mustParse(t, nil)
	if v := p.OptionalTime(1); v != some(sentence.NMEATime{Hour: 18, Minute: 37, Second: 30}) {
		t.Errorf("unexpected time %+v", v)
	}

	if v := p.OptionalTime(13); v.Valid {
		t.Errorf("expected an absent time but got %+v", v)
	}

	assertNoError(t, p)

	p = mustParse(t, map[int]string{1: "250000"})
	if v := p.OptionalTime(1); v.Valid {
		t.Errorf("expected an absent time but got %+v", v)
	}

	assertError(t, p, 1,
		"sentence segment [1] must be a time in hhmmss.sss format but was \"250000\": hour 25 out of range [0, 23]")
}

func TestParser_OptionalDate(t *testing.T) {
	p := mustParse(t, map[int]string{1: "080301"})
	if v := p.OptionalDate(1); v != some(sentence.NMEADate{Day: 8, Month: 3, Year: 1}) {
		t.Errorf("unexpected date %+v", v)
	}

	if v := p.OptionalDate(13); v.Valid {
		t.Errorf("expected an absent date but got %+v", v)
	}

	assertNoError(t, p)

	p = mustParse(t, map[int]string{1: "321201"})
	if v := p.OptionalDate(1); v.Valid {
		t.Errorf("expected an absent date but got %+v", v)
	}

	assertError(t, p, 1,
		"sentence segment [1] must be a date in ddmmyy format but was \"321201\": day 32 out of range [1, 31]")
}

// --- Angles ------------------------------------------------------------------

func TestParser_Latitude(t *testing.T) {
	tests := []struct {
		value, hemi string
		expected    sentence.Optional[float64]
		errSeg      int    // 0 if no error is expected
		errMsg      string // without the "sentence segment [n] " prefix
	}{
		{value: "4807.038", hemi: "N", expected: some(48 + 7.038/60)},
		{value: "4807.038", hemi: "s", expected: some(-(48 + 7.038/60))},
		{value: "0000.000", hemi: "N", expected: some(0.0)},
		{value: "9000.000", hemi: "S", expected: some(-90.0)},
		{value: "0007.5", hemi: "N", expected: some(7.5 / 60)},
		{value: "04807.038", hemi: "N", expected: some(48 + 7.038/60)},
		{value: "4807", hemi: "N", expected: some(48 + 7.0/60)},
		{value: "4860.000", hemi: "N", expected: some(49.0)},
		{value: "8960.0000", hemi: "N", expected: some(90.0)},
		{value: "48.1173", hemi: "N", errSeg: 2, errMsg: "must be an angle in ddmm.mmmm format but was \"48.1173\""},
		{value: "807.038", hemi: "N", errSeg: 2, errMsg: "must be an angle in ddmm.mmmm format but was \"807.038\""},
		{value: "7.5", hemi: "N", errSeg: 2, errMsg: "must be an angle in ddmm.mmmm format but was \"7.5\""},
		{value: ".5", hemi: "N", errSeg: 2, errMsg: "must be an angle in ddmm.mmmm format but was \".5\""},
		{value: "4860.001", hemi: "N", errSeg: 2, errMsg: "must have at most 60 minutes but was \"4860.001\""},
		{value: "8960.001", hemi: "N", errSeg: 2, errMsg: "must have at most 60 minutes but was \"8960.001\""},
		{value: "", hemi: "", expected: sentence.Optional[float64]{}},
		{value: "", hemi: "N", errSeg: 2, errMsg: "must not be empty when segment [3] is \"N\""},
		{value: "4807.038", hemi: "", errSeg: 3, errMsg: "must not be empty when segment [2] is \"4807.038\""},
		{value: "4807.038", hemi: "E", errSeg: 3, errMsg: "must be \"N\" or \"S\" but was \"E\""},
		{value: "9000.001", hemi: "N", errSeg: 2, errMsg: "must be at most 90 degrees but was \"9000.001\""},
		{value: "9100.000", hemi: "N", errSeg: 2, errMsg: "must be at most 90 degrees but was \"9100.000\""},
		{value: "4899.000", hemi: "N", errSeg: 2, errMsg: "must have at most 60 minutes but was \"4899.000\""},
		{value: "-4807.038", hemi: "N", errSeg: 2,
			errMsg: "must be an angle in ddmm.mmmm format but was \"-4807.038\""},
		{value: "+4807.038", hemi: "N", errSeg: 2,
			errMsg: "must be an angle in ddmm.mmmm format but was \"+4807.038\""},
		{value: "48o7.038", hemi: "N", errSeg: 2, errMsg: "must be an angle in ddmm.mmmm format but was \"48o7.038\""},
		{value: strings.Repeat("9", 30) + "00", hemi: "N", errSeg: 2,
			errMsg: "must be at most 90 degrees but was \"" + strings.Repeat("9", 30) + "00\""},
	}
	for _, tt := range tests {
		t.Run(tt.value+","+tt.hemi, func(t *testing.T) {
			p := mustParse(t, map[int]string{2: tt.value, 3: tt.hemi})
			actual := p.Latitude(2, 3)

			if tt.errSeg != 0 {
				assertError(t, p, tt.errSeg, fmt.Sprintf("sentence segment [%d] %s", tt.errSeg, tt.errMsg))

				if actual.Valid {
					t.Errorf("expected an absent value but got %+v", actual)
				}

				return
			}

			assertNoError(t, p)

			if actual.Valid != tt.expected.Valid || math.Abs(actual.V-tt.expected.V) > 1e-12 {
				t.Errorf("expected %+v but got %+v", tt.expected, actual)
			}
		})
	}
}

func TestParser_Longitude(t *testing.T) {
	p := mustParse(t, nil)
	if v := p.Longitude(4, 5); !v.Valid || math.Abs(v.V+(121+2.482/60)) > 1e-12 {
		t.Errorf("unexpected longitude %+v", v)
	}

	assertNoError(t, p)

	p = mustParse(t, map[int]string{4: "18000.000", 5: "e"})
	if v := p.Longitude(4, 5); v != some(180.0) {
		t.Errorf("expected 180 but got %+v", v)
	}

	p = mustParse(t, map[int]string{4: "814.4495", 5: "E"})
	p.Longitude(4, 5)
	assertError(t, p, 4, "sentence segment [4] must be an angle in dddmm.mmmm format but was \"814.4495\"")

	p = mustParse(t, map[int]string{4: "17960.000", 5: "W"})
	if v := p.Longitude(4, 5); v != some(-180.0) {
		t.Errorf("expected -180 but got %+v", v)
	}

	p = mustParse(t, map[int]string{4: "18000.001"})
	p.Longitude(4, 5)
	assertError(t, p, 4, "sentence segment [4] must be at most 180 degrees but was \"18000.001\"")

	p = mustParse(t, map[int]string{5: "N"})
	p.Longitude(4, 5)
	assertError(t, p, 5, "sentence segment [5] must be \"E\" or \"W\" but was \"N\"")
}

func TestParser_Signed(t *testing.T) {
	good := map[[2]string]sentence.Optional[float64]{
		{"015.5", "E"}: some(15.5), {"7.1", "w"}: some(-7.1), {"01.", "W"}: some(-1.0), {"180", "E"}: some(180.0),
		{"0", "E"}: some(0.0), {"", ""}: {}, {"", "W"}: {}, {"", "e"}: {}, {"999.9", "E"}: some(999.9),
	}
	for in, expected := range good {
		p := mustParse(t, map[int]string{9: in[0], 10: in[1]})
		if v := p.Signed(9, 10, "E", "W"); v != expected {
			t.Errorf("%v: expected %+v but got %+v", in, expected, v)
		}

		assertNoError(t, p)
	}

	bad := map[[2]string]string{
		{"-1", "E"}:  "sentence segment [9] must be an unsigned decimal number but was \"-1\"",
		{"+1", "E"}:  "sentence segment [9] must be an unsigned decimal number but was \"+1\"",
		{"bad", "E"}: "sentence segment [9] must be a decimal number but was \"bad\"",
		{"1", "X"}:   "sentence segment [10] must be \"E\" or \"W\" but was \"X\"",
		{"1", ""}:    "sentence segment [10] must not be empty when segment [9] is \"1\"",
		{"", "X"}:    "sentence segment [10] must be \"E\" or \"W\" but was \"X\"",
	}
	for in, msg := range bad {
		p := mustParse(t, map[int]string{9: in[0], 10: in[1]})
		if v := p.Signed(9, 10, "E", "W"); v.Valid {
			t.Errorf("%v: expected an absent value but got %+v", in, v)
		}

		if p.Err() == nil || p.Err().Error() != msg {
			t.Errorf("%v: expected error %q but got %v", in, msg, p.Err())
		}
	}
}

// --- Enums -------------------------------------------------------------------

type testEnum int

func (e *testEnum) UnmarshalText(text []byte) error {
	if string(text) != "N" {
		return errors.New("not a testEnum")
	}

	*e = 1

	return nil
}

func TestEnum(t *testing.T) {
	p := mustParse(t, nil)
	if v := Enum[testEnum](p, 3, "a testEnum"); v != 1 {
		t.Errorf("expected 1 but got %v", v)
	}

	if v := Enum[testEnum](p, 13, "a testEnum"); v != 0 { // segment [13] is empty
		t.Errorf("expected 0 but got %v", v)
	}

	assertNoError(t, p)

	if v := Enum[testEnum](p, 5, "a testEnum"); v != 0 { // segment [5] is "W"
		t.Errorf("expected 0 but got %v", v)
	}

	assertError(t, p, 5, "sentence segment [5] must be a testEnum but was \"W\"")
}

// --- Error handling ----------------------------------------------------------

func TestParser_Fail(t *testing.T) {
	p := mustParse(t, nil)
	p.Fail(7, "must be less than segment [6]")
	assertError(t, p, 7, "sentence segment [7] must be less than segment [6]")

	p.Fail(2, "ignored")
	assertError(t, p, 7, "") // the first error wins
}

func TestParser_firstErrorWins(t *testing.T) {
	p := mustParse(t, nil)
	Enum[testEnum](p, 5, "a testEnum") // fails at [5]
	p.OptionalInt(2, 0, 9)             // would fail at [2]
	p.Latitude(4, 99)                  // would fail at [99]
	p.Address("GLL")                   // would fail at [0]

	if v := p.OptionalFloat(9, 0, 1000); v.Valid {
		t.Errorf("accessors should return absent values after an error, but got %+v", v)
	}

	assertError(t, p, 5, "")
}

func TestParser_indexBounds(t *testing.T) {
	inf := math.Inf(1)
	accessors := map[string]func(p *Parser, i int){
		"Raw":           func(p *Parser, i int) { p.Raw(i) },
		"OptionalFloat": func(p *Parser, i int) { p.OptionalFloat(i, -inf, inf) },
		"Measure":       func(p *Parser, i int) { p.Measure(i, 10, "M", -inf, inf) },
		"Measure unit":  func(p *Parser, i int) { p.Measure(9, i, "M", -inf, inf) },
		"OptionalInt":   func(p *Parser, i int) { p.OptionalInt(i, math.MinInt, math.MaxInt) },
		"RequiredInt":   func(p *Parser, i int) { p.RequiredInt(i, math.MinInt, math.MaxInt) },
		"OptionalTime":  func(p *Parser, i int) { p.OptionalTime(i) },
		"OptionalDate":  func(p *Parser, i int) { p.OptionalDate(i) },
		"Latitude":      func(p *Parser, i int) { p.Latitude(i, 3) },
		"Latitude hemi": func(p *Parser, i int) { p.Latitude(2, i) },
		"Longitude":     func(p *Parser, i int) { p.Longitude(i, 5) },
		"Signed":        func(p *Parser, i int) { p.Signed(i, 10, "E", "W") },
		"Enum":          func(p *Parser, i int) { Enum[testEnum](p, i, "a testEnum") },
		"HexDigit":      func(p *Parser, i int) { p.OptionalHexDigit(i, 0, 15) },
	}
	for name, access := range accessors {
		for _, i := range []int{-1, math.MinInt, 15, math.MaxInt} {
			t.Run(fmt.Sprintf("%s(%d)", name, i), func(t *testing.T) {
				p := mustParse(t, nil)
				access(p, i) // must not panic
				assertError(t, p, i, fmt.Sprintf("sentence segment [%d] is missing (the sentence has 15 segments)", i))
			})
		}
	}
}

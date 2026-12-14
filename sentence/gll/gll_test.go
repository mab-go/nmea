package gll

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/mab-go/nmea/internal/nmeatest"
	"github.com/mab-go/nmea/sentence"
)

var (
	some       = nmeatest.Some[float64]
	withChecks = nmeatest.WithChecksum
)

func at(h, m, s, ms int) sentence.Optional[sentence.NMEATime] {
	return nmeatest.Some(sentence.NMEATime{Hour: h, Minute: m, Second: s, Millisecond: ms})
}

// baseBody is a valid GLL sentence body (without "$" and checksum) that bad test vectors modify.
const baseBody = "GPGLL,3723.2475,N,12158.3416,W,161229.487,A,A"

// withField returns baseBody, framed as a sentence, with element [i] replaced by v.
func withField(i int, v string) string {
	fields := strings.Split(baseBody, ",")
	fields[i] = v

	return withChecks(strings.Join(fields, ","))
}

type testVec struct {
	input    string
	expected GLL
}

var goodTestData = map[string]testVec{
	// Source: NMEA Simulator output, modified to vary the mode
	"NMEA Simulator [D]": {
		input: "$GPGLL,3157.905722,S,11551.681852,E,215052.603,A,D*4F",
		expected: GLL{
			Talker:     "GP",
			Latitude:   some(-(31 + 57.905722/60)),
			Longitude:  some(115 + 51.681852/60),
			FixTime:    at(21, 50, 52, 603),
			DataStatus: sentence.ValidDataStatus,
			Mode:       sentence.DifferentialMode,
		},
	},
	"NMEA Simulator [E]": {
		input: "$GPGLL,3157.905722,S,11551.681852,E,215102.604,A,E*4D",
		expected: GLL{
			Talker:     "GP",
			Latitude:   some(-(31 + 57.905722/60)),
			Longitude:  some(115 + 51.681852/60),
			FixTime:    at(21, 51, 2, 604),
			DataStatus: sentence.ValidDataStatus,
			Mode:       sentence.EstimatedMode,
		},
	},
	"NMEA Simulator [M]": {
		input: "$GPGLL,3726.489023,N,12212.446039,W,214827.478,A,M*4C",
		expected: GLL{
			Talker:     "GP",
			Latitude:   some(37 + 26.489023/60),
			Longitude:  some(-(122 + 12.446039/60)),
			FixTime:    at(21, 48, 27, 478),
			DataStatus: sentence.ValidDataStatus,
			Mode:       sentence.ManualInputMode,
		},
	},
	// Source: https://www.rfwireless-world.com/Terminology/GPS-sentences-or-NMEA-sentences.html
	"RF Wireless World": {
		input: "$GPGLL,3723.2475,N,12158.3416,W,161229.487,A,A*41",
		expected: GLL{
			Talker:     "GP",
			Latitude:   some(37 + 23.2475/60),
			Longitude:  some(-(121 + 58.3416/60)),
			FixTime:    at(16, 12, 29, 487),
			DataStatus: sentence.ValidDataStatus,
			Mode:       sentence.AutonomousMode,
		},
	},
	// Source: u-blox receivers before the first fix
	"u-blox [no fix]": {
		input: "$GPGLL,,,,,,V,N*64",
		expected: GLL{
			Talker:     "GP",
			DataStatus: sentence.InvalidDataStatus,
			Mode:       sentence.InvalidMode,
		},
	},
	// Scenario: the u-blox output format once the time is known but before a position fix
	"u-blox format [no fix, time known]": {
		input: "$GPGLL,,,,,092725.00,V,N*41",
		expected: GLL{
			Talker:     "GP",
			FixTime:    at(9, 27, 25, 0),
			DataStatus: sentence.InvalidDataStatus,
			Mode:       sentence.InvalidMode,
		},
	},
	// Source: the classic NMEA 1.5 example: position only, no time, status, or mode
	"NMEA 1.5 [position only]": {
		input: "$GPGLL,3751.65,S,14507.36,E*77",
		expected: GLL{
			Talker:    "GP",
			Latitude:  some(-(37 + 51.65/60)),
			Longitude: some(145 + 7.36/60),
		},
	},
	// Scenario: position and time but no status
	"Position and Time Only": {
		input: "$GPGLL,4916.45,N,12311.12,W,225444*5C",
		expected: GLL{
			Talker:    "GP",
			Latitude:  some(49 + 16.45/60),
			Longitude: some(-(123 + 11.12/60)),
			FixTime:   at(22, 54, 44, 0),
		},
	},
	// Source: the classic NMEA 2.0 example; the Mode field (added in NMEA 2.3) is absent
	"NMEA 2.0 [no Mode]": {
		input: "$GPGLL,4916.45,N,12311.12,W,225444,A*31",
		expected: GLL{
			Talker:     "GP",
			Latitude:   some(49 + 16.45/60),
			Longitude:  some(-(123 + 11.12/60)),
			FixTime:    at(22, 54, 44, 0),
			DataStatus: sentence.ValidDataStatus,
		},
	},
	// Scenario: a multi-GNSS ("GN") talker in NMEA 4.10 RTK mode, with a lower-case checksum
	"GN Talker [RTK]": {
		input: "$GNGLL,4717.11364,N,00833.91565,E,092321.00,A,R*6d",
		expected: GLL{
			Talker:     "GN",
			Latitude:   some(47 + 17.11364/60),
			Longitude:  some(8 + 33.91565/60),
			FixTime:    at(9, 23, 21, 0),
			DataStatus: sentence.ValidDataStatus,
			Mode:       sentence.RTKMode,
		},
	},
	// Scenario: every range at a bound, the simulator mode, and an ignored extra trailing field
	"Range Bounds and Extra Field": {
		input: withChecks("GPGLL,9000.000,N,18000.000,E,235960.999,V,S,EXTRA"),
		expected: GLL{
			Talker:     "GP",
			Latitude:   some(90),
			Longitude:  some(180),
			FixTime:    at(23, 59, 60, 999),
			DataStatus: sentence.InvalidDataStatus,
			Mode:       sentence.SimulatorMode,
		},
	},
}

type badVec struct {
	input   string
	segment int
	errMsg  string // the message without the "sentence segment [n] " prefix
}

var badTestData = map[string]badVec{
	"Wrong Type": {input: withField(0, "GPFOO"), segment: 0,
		errMsg: "must be \"??GLL\" (any talker, case insensitive) but was \"GPFOO\": unexpected sentence type"},
	"Bad Latitude": {input: withField(1, "bad"), segment: 1,
		errMsg: "must be an angle in (d)ddmm.mmmm format but was \"bad\""},
	"Latitude Minutes": {input: withField(1, "3760.000"), segment: 1,
		errMsg: "must have fewer than 60 minutes but was \"3760.000\""},
	"Latitude Above 90": {input: withField(1, "9100"), segment: 1,
		errMsg: "must be at most 90 degrees but was \"9100\""},
	"Latitude Without Value": {input: withField(1, ""), segment: 1,
		errMsg: "must not be empty when segment [2] is \"N\""},
	"Bad NorthSouth": {input: withField(2, "X"), segment: 2,
		errMsg: "must be \"N\" or \"S\" but was \"X\""},
	"Latitude Without Hemisphere": {input: withField(2, ""), segment: 2,
		errMsg: "must not be empty when segment [1] is \"3723.2475\""},
	"Bad Longitude": {input: withField(3, "bad"), segment: 3,
		errMsg: "must be an angle in (d)ddmm.mmmm format but was \"bad\""},
	"Longitude Above 180": {input: withField(3, "18100"), segment: 3,
		errMsg: "must be at most 180 degrees but was \"18100\""},
	"Bad EastWest": {input: withField(4, "X"), segment: 4,
		errMsg: "must be \"E\" or \"W\" but was \"X\""},
	"Bad FixTime": {input: withField(5, "bad"), segment: 5,
		errMsg: "must be a time in hhmmss.sss format but was \"bad\": integer part must be 4 to 6 digits"},
	"Bad DataStatus": {input: withField(6, "X"), segment: 6,
		errMsg: "must be a DataStatus but was \"X\""},
	"Bad Mode": {input: withField(7, "X"), segment: 7,
		errMsg: "must be a Mode but was \"X\""},
	"Too Few Segments": {input: withChecks("GPGLL,4916.45,N,12311.12"), segment: 4,
		errMsg: "is missing (the sentence has 4 segments)"},
}

// assertGLL fails t unless got equals want, comparing coordinates to within
// nmeatest.CoordinateTolerance.
func assertGLL(t *testing.T, want, got GLL) {
	t.Helper()
	nmeatest.AssertCoordinate(t, "Latitude", want.Latitude, got.Latitude)
	nmeatest.AssertCoordinate(t, "Longitude", want.Longitude, got.Longitude)

	want.Latitude, want.Longitude = got.Latitude, got.Longitude
	if !reflect.DeepEqual(want, got) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestParse_goodData(t *testing.T) {
	for title, vec := range goodTestData {
		t.Run(title, func(t *testing.T) {
			actual, err := Parse(vec.input)
			if err != nil {
				t.Fatalf("parsing failed: %v", err)
			}

			assertGLL(t, vec.expected, *actual)
		})
	}
}

func TestParse_badData(t *testing.T) {
	for title, vec := range badTestData {
		t.Run(title, func(t *testing.T) {
			actual, err := Parse(vec.input)
			if actual != nil {
				t.Errorf("result should have been nil but was %+v", actual)
			}

			var pe *sentence.ParsingError
			if !errors.As(err, &pe) || pe.Segment != vec.segment {
				t.Fatalf("expected a *sentence.ParsingError for segment [%d] but got %v", vec.segment, err)
			}

			if expected := fmt.Sprintf("sentence segment [%d] %s", vec.segment, vec.errMsg); err.Error() != expected {
				t.Errorf("error should have been %q but was %q", expected, err.Error())
			}

			expectedCategory := nmeatest.Field
			if vec.segment == 0 {
				expectedCategory = nmeatest.WrongType
			}

			if category, ok := nmeatest.Classify(err); !ok || category != expectedCategory {
				t.Errorf("error should be in category %q but was %q (ok=%v)", expectedCategory, category, ok)
			}
		})
	}
}

func TestParse_errorKinds(t *testing.T) {
	tests := map[string]struct {
		input string
		want  error
	}{
		"Checksum Mismatch":       {input: "$GPGLL,3723.2475,N,12158.3416,W,161229.487,A,A*FE", want: sentence.ErrChecksumMismatch},
		"Missing Start Delimiter": {input: "GPGLL,3723.2475,N,12158.3416,W,161229.487,A,A*41", want: sentence.ErrMalformedSentence},
		"Missing Checksum":        {input: "$GPGLL,3723.2475,N,12158.3416,W,161229.487,A,A", want: sentence.ErrMalformedSentence},
		"Unexpected Type":         {input: "$GPGGA,174800.864,4002.741,N,07618.550,W,1,12,1.0,0.0,M,0.0,M,,*70", want: sentence.ErrUnexpectedType},
	}
	for title, tt := range tests {
		t.Run(title, func(t *testing.T) {
			result, err := Parse(tt.input)
			if result != nil {
				t.Errorf("result should have been nil but was %+v", result)
			}

			if !errors.Is(err, tt.want) {
				t.Errorf("errors.Is(%v, %v) should have been true", err, tt.want)
			}
		})
	}
}

func TestParse_lineTerminators(t *testing.T) {
	for _, term := range []string{"\r\n", "\n"} {
		t.Run(fmt.Sprintf("%q", term), func(t *testing.T) {
			if _, err := Parse(goodTestData["RF Wireless World"].input + term); err != nil {
				t.Errorf("parsing a sentence ending in %q failed: %v", term, err)
			}
		})
	}
}

func TestParse_firstErrorWins(t *testing.T) {
	_, err := Parse(withChecks("GPGLL,3723.2475,X,bad,W,bad,X,X"))

	var pe *sentence.ParsingError
	if !errors.As(err, &pe) || pe.Segment != 2 {
		t.Errorf("expected the error for segment [2] but got %v", err)
	}
}

func TestGLL_NMEASentence(t *testing.T) {
	var s sentence.NMEASentence = GLL{Talker: "GN"}
	if s.TalkerID() != "GN" || s.SentenceType() != "GLL" {
		t.Errorf("unexpected TalkerID %q or SentenceType %q", s.TalkerID(), s.SentenceType())
	}
}

// checkInvariants fails t if g breaks a guarantee documented on GLL.
func checkInvariants(t *testing.T, g *GLL) {
	t.Helper()

	if !nmeatest.IsTalker(g.Talker) {
		t.Errorf("invalid Talker %q", g.Talker)
	}

	nmeatest.CheckRange(t, "Latitude", g.Latitude, -90, 90)
	nmeatest.CheckRange(t, "Longitude", g.Longitude, -180, 180)
	nmeatest.CheckTime(t, "FixTime", g.FixTime)

	if g.DataStatus != 0 && !g.DataStatus.IsADataStatus() {
		t.Errorf("invalid DataStatus %d", g.DataStatus)
	}

	if g.Mode != 0 && !g.Mode.IsAMode() {
		t.Errorf("invalid Mode %d", g.Mode)
	}
}

func FuzzParse(f *testing.F) {
	for _, vec := range goodTestData {
		f.Add(vec.input)
	}

	for _, vec := range badTestData {
		f.Add(vec.input)
	}

	f.Fuzz(func(t *testing.T, s string) {
		result, err := Parse(s)
		if err != nil {
			if result != nil {
				t.Fatalf("result should be nil on error but was %+v", result)
			}

			if category, ok := nmeatest.Classify(err); !ok || category == nmeatest.Unsupported {
				t.Fatalf("error %q breaks the error contract", err)
			}

			return
		}

		checkInvariants(t, result)

		if again, _ := Parse(s); !reflect.DeepEqual(result, again) {
			t.Fatalf("parsing is not deterministic: %+v then %+v", result, again)
		}
	})
}

func ExampleParse() {
	for _, s := range []string{
		"$GNGLL,4717.11364,N,00833.91565,E,092321.00,A,A*7E", // NMEA 2.3+
		"$GPGLL,4916.45,N,12311.12,W,225444,A*31",            // NMEA 2.0: no Mode
	} {
		gll, err := Parse(s)
		if err != nil {
			fmt.Println(err)

			continue
		}

		fmt.Printf("%s: %.5f, %.5f at %v, status %v, mode %q\n",
			gll.Talker, gll.Latitude.V, gll.Longitude.V, gll.FixTime, gll.DataStatus, gll.Mode)
	}
	// Output:
	// GN: 47.28523, 8.56526 at 092321.000, status A, mode "A"
	// GP: 49.27417, -123.18533 at 225444.000, status A, mode "Mode(0)"
}

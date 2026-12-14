package gpgll

import (
	"errors"
	"fmt"
	"testing"

	"github.com/mab-go/nmea/sentence"
)

type testVec struct {
	input    string
	expected GPGLL
	errMsg   string
}

var goodTestData = map[string]testVec{
	"NMEASimulator (Modified) [1/4]": {
		input: "$GPGLL,3157.905722,S,11551.681852,E,215052.603,A,D*4F",
		expected: GPGLL{
			Latitude:   3157.905722,
			NorthSouth: South,
			Longitude:  11551.681852,
			EastWest:   East,
			FixTime:    sentence.NMEATime{Hour: 21, Minute: 50, Second: 52, Millisecond: 603},
			DataStatus: ValidDataStatus,
			Mode:       DifferentialMode,
		},
	},
	"NMEA Simulator (Modified) [2/4]": {
		input: "$GPGLL,3157.905722,S,11551.681852,E,215102.604,A,E*4D",
		expected: GPGLL{
			Latitude:   3157.905722,
			NorthSouth: South,
			Longitude:  11551.681852,
			EastWest:   East,
			FixTime:    sentence.NMEATime{Hour: 21, Minute: 51, Second: 2, Millisecond: 604},
			DataStatus: ValidDataStatus,
			Mode:       EstimatedMode,
		},
	},
	"NMEA Simulator (Modified) [3/4]": {
		input: "$GPGLL,3726.489023,N,12212.446039,W,214827.478,A,M*4C",
		expected: GPGLL{
			Latitude:   3726.489023,
			NorthSouth: North,
			Longitude:  12212.446039,
			EastWest:   West,
			FixTime:    sentence.NMEATime{Hour: 21, Minute: 48, Second: 27, Millisecond: 478},
			DataStatus: ValidDataStatus,
			Mode:       ManualInputMode,
		},
	},
	"NMEA Simulator (Modified) [4/4]": {
		input: "$GPGLL,3726.489023,N,12212.446039,W,214916.479,A,A*42",
		expected: GPGLL{
			Latitude:   3726.489023,
			NorthSouth: North,
			Longitude:  12212.446039,
			EastWest:   West,
			FixTime:    sentence.NMEATime{Hour: 21, Minute: 49, Second: 16, Millisecond: 479},
			DataStatus: ValidDataStatus,
			Mode:       AutonomousMode,
		},
	},
	// Example from https://www.rfwireless-world.com/Terminology/GPS-sentences-or-NMEA-sentences.html
	"RF Wireless World Example": {
		input: "$GPGLL,3723.2475,N,12158.3416,W,161229.487,A,A*41",
		expected: GPGLL{
			Latitude:   3723.2475,
			NorthSouth: North,
			Longitude:  12158.3416,
			EastWest:   West,
			FixTime:    sentence.NMEATime{Hour: 16, Minute: 12, Second: 29, Millisecond: 487},
			DataStatus: ValidDataStatus,
			Mode:       AutonomousMode,
		},
	},
	// Source: u-blox receivers before the first fix
	"u-blox [no fix]": {
		input: "$GPGLL,,,,,,V,N*64",
		expected: GPGLL{
			DataStatus: InvalidDataStatus,
			Mode:       InvalidMode,
		},
	},
	// Scenario: u-blox output format once time is known but before a position fix
	"u-blox format [no fix, time known]": {
		input: "$GPGLL,,,,,092725.00,V,N*41",
		expected: GPGLL{
			FixTime:    sentence.NMEATime{Hour: 9, Minute: 27, Second: 25},
			DataStatus: InvalidDataStatus,
			Mode:       InvalidMode,
		},
	},
	// Classic NMEA 1.5 example: position only, no time, status, or mode
	"NMEA 1.5 [position only]": {
		input: "$GPGLL,3751.65,S,14507.36,E*77",
		expected: GPGLL{
			Latitude:   3751.65,
			NorthSouth: South,
			Longitude:  14507.36,
			EastWest:   East,
		},
	},
	// Scenario: position and time but no status
	"Position and time only": {
		input: "$GPGLL,4916.45,N,12311.12,W,225444*5C",
		expected: GPGLL{
			Latitude:   4916.45,
			NorthSouth: North,
			Longitude:  12311.12,
			EastWest:   West,
			FixTime:    sentence.NMEATime{Hour: 22, Minute: 54, Second: 44},
		},
	},
	// Classic NMEA 2.0 example: the Mode field (added in NMEA 2.3) is absent
	"NMEA 2.0 [no Mode field]": {
		input: "$GPGLL,4916.45,N,12311.12,W,225444,A*31",
		expected: GPGLL{
			Latitude:   4916.45,
			NorthSouth: North,
			Longitude:  12311.12,
			EastWest:   West,
			FixTime:    sentence.NMEATime{Hour: 22, Minute: 54, Second: 44},
			DataStatus: ValidDataStatus,
		},
	},
}

var badTestData = map[string]testVec{
	"Bad SentenceType": {
		input:  "$GPFOO,3723.2475,N,12158.3416,W,161229.487,A,A*40",
		errMsg: "sentence segment [0] must be \"GPGLL\" (case insensitive) but was \"GPFOO\": unexpected sentence type",
	},
	"Bad Latitude": {
		input:  "$GPGLL,bad_Latitude,N,12158.3416,W,161229.487,A,A*66",
		errMsg: "sentence segment [1] must be parsable as a float64 but was \"bad_Latitude\"",
	},
	"Bad NorthSouth": {
		input:  "$GPGLL,3723.2475,bad_NorthSouth,12158.3416,W,161229.487,A,A*2D",
		errMsg: "sentence segment [2] must be parsable as a NorthSouth but was \"bad_NorthSouth\"",
	},
	"Bad Longitude": {
		input:  "$GPGLL,3723.2475,N,bad_Longitude,W,161229.487,A,A*2B",
		errMsg: "sentence segment [3] must be parsable as a float64 but was \"bad_Longitude\"",
	},
	"Bad EastWest": {
		input:  "$GPGLL,3723.2475,N,12158.3416,bad_EastWest,161229.487,A,A*38",
		errMsg: "sentence segment [4] must be parsable as an EastWest but was \"bad_EastWest\"",
	},
	"Bad FixTime": {
		input:  "$GPGLL,3723.2475,N,12158.3416,W,bad_FixTime,A,A*01",
		errMsg: "sentence segment [5] must be parsable as an NMEATime but was \"bad_FixTime\": integer part must be 4 to 6 digits",
	},
	"Bad DataStatus": {
		input:  "$GPGLL,3723.2475,N,12158.3416,W,161229.487,bad_DataStatus,A*3C",
		errMsg: "sentence segment [6] must be parsable as a DataStatus but was \"bad_DataStatus\"",
	},
	"Bad Mode": {
		input:  "$GPGLL,3723.2475,N,12158.3416,W,161229.487,A,bad_Mode*1B",
		errMsg: "sentence segment [7] must be parsable as a Mode but was \"bad_Mode\"",
	},
}

func assertMatches(t *testing.T, title, field string, expected, actual interface{}) {
	t.Helper()
	if actual != expected {
		t.Errorf("%s should have been %v but was %v for NMEA input \"%v\"", field, expected, actual, title)
	}
}

func TestParse_goodData(t *testing.T) {
	for title, vec := range goodTestData {
		t.Run(title, func(t *testing.T) {
			actual, err := Parse(vec.input)
			if err != nil {
				t.Fatalf("error creating GPGLL from NMEA input \"%v\": %v", title, err)
			}

			expected := vec.expected
			assertMatches(t, title, "Latitude", expected.Latitude, actual.Latitude)
			assertMatches(t, title, "NorthSouth", expected.NorthSouth, actual.NorthSouth)
			assertMatches(t, title, "Longitude", expected.Longitude, actual.Longitude)
			assertMatches(t, title, "EastWest", expected.EastWest, actual.EastWest)
			assertMatches(t, title, "FixTime", expected.FixTime, actual.FixTime)
			assertMatches(t, title, "DataStatus", expected.DataStatus, actual.DataStatus)
			assertMatches(t, title, "Mode", expected.Mode, actual.Mode)
		})
	}
}

func TestParse_invalidChecksum(t *testing.T) {
	gpgll, err := Parse("$GPGLL,3723.2475,N,12158.3416,W,161229.487,A,A*FE")
	if err == nil {
		t.Error("checksum verification passed (but should not have)")
	}

	if gpgll != nil {
		t.Errorf("Parse result was incorrect, got: %v, want: %v", gpgll, nil)
	}

	expected := "checksum mismatch: calculated checksum value \"41\" does not match sentence-specified value of \"FE\""
	if err.Error() != expected {
		t.Errorf("err.Error() is incorrect, got: %v, want: %v", err.Error(), expected)
	}
}

func TestParse_badSegments(t *testing.T) {
	for title, vec := range badTestData {
		t.Run(title, func(t *testing.T) {
			gpgll, err := Parse(vec.input)
			if err == nil {
				t.Fatalf("parsing succeeded (but should not have) for test sentence %q", title)
			}

			if gpgll != nil {
				t.Fatalf("result should have been <nil> but was %v for test sentence %q", gpgll, title)
			}

			if err.Error() != vec.errMsg {
				t.Fatalf("error message should have been '%v' but was '%v' for test sentence %q", vec.errMsg, err.Error(), title)
			}
		})
	}
}

func TestGPGLL_GetSentenceType(t *testing.T) {
	gpgll := &GPGLL{}
	if st := gpgll.GetSentenceType(); st != "GPGLL" {
		t.Errorf("GetSentenceType() should have returned \"GPGLL\" but returned \"%v\"", st)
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
				t.Errorf("result should have been <nil> but was %v", result)
			}
			if !errors.Is(err, tt.want) {
				t.Errorf("errors.Is(%v, %v) should have been true", err, tt.want)
			}
		})
	}
}

func TestParse_badSegmentsAreParsingErrors(t *testing.T) {
	for title, vec := range badTestData {
		t.Run(title, func(t *testing.T) {
			_, err := Parse(vec.input)
			var pe *sentence.ParsingError
			if !errors.As(err, &pe) {
				t.Fatalf("error should have been a *sentence.ParsingError but was %T (%v)", err, err)
			}
		})
	}
}

func TestParse_lineTerminators(t *testing.T) {
	for _, term := range []string{"\r\n", "\n"} {
		t.Run(fmt.Sprintf("%q", term), func(t *testing.T) {
			if _, err := Parse("$GPGLL,3723.2475,N,12158.3416,W,161229.487,A,A*41" + term); err != nil {
				t.Errorf("parsing a sentence ending in %q failed: %v", term, err)
			}
		})
	}
}

func TestParse_modes(t *testing.T) {
	tests := map[string]Mode{
		"$GPGLL,4916.45,N,12311.12,W,225444,A,A*5C": AutonomousMode,
		"$GPGLL,4916.45,N,12311.12,W,225444,A,S*4E": SimulatorMode,
		"$GPGLL,4916.45,N,12311.12,W,225444,A,F*5B": FloatRTKMode,
		"$GPGLL,4916.45,N,12311.12,W,225444,A,R*4F": RTKMode,
		"$GPGLL,4916.45,N,12311.12,W,225444,A,P*4D": PreciseMode,
	}
	for input, expected := range tests {
		t.Run(expected.String(), func(t *testing.T) {
			actual, err := Parse(input)
			if err != nil {
				t.Fatalf("parsing failed: %v", err)
			}
			if actual.Mode != expected {
				t.Errorf("Mode should have been %v but was %v", expected, actual.Mode)
			}
		})
	}
}

func TestParse_truncated(t *testing.T) {
	// The position (elements [1]-[4]) is required in every NMEA version.
	_, err := Parse("$GPGLL,4916.45,N,12311.12*0A")
	expected := "sentence segment [4] is out of range (sentence has 4 segments)"
	if err == nil || err.Error() != expected {
		t.Errorf("error should have been %q but was %v", expected, err)
	}
}

func ExampleParse() {
	s := "$GPGLL,3723.2475,N,12158.3416,W,161229.487,A,A*41"
	gpgll, err := Parse(s)
	_ = err

	fmt.Printf("%+v", gpgll)
	// Output:
	// &{Latitude:3723.2475 NorthSouth:N Longitude:12158.3416 EastWest:W FixTime:161229.487 DataStatus:A Mode:A}
}

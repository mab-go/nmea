package vtg

import (
	"errors"
	"fmt"
	"math"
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

// baseBody is a valid VTG sentence body (without "$" and checksum) that bad test vectors modify.
const baseBody = "GPVTG,054.7,T,034.4,M,005.5,N,010.2,K,A"

// withField returns baseBody, framed as a sentence, with element [i] replaced by v.
func withField(i int, v string) string {
	fields := strings.Split(baseBody, ",")
	fields[i] = v

	return withChecks(strings.Join(fields, ","))
}

type testVec struct {
	input    string
	expected VTG
}

var goodTestData = map[string]testVec{
	// Source: testdata/corpus/gpsd/garmin17n.log, line 16: stationary, with literal zero speeds
	"Garmin 17N [differential, stationary]": {
		input: "$GPVTG,226,T,222,M,000.0,N,0000.0,K,D*12",
		expected: VTG{
			Talker:         "GP",
			TrueCourse:     some(226),
			MagneticCourse: some(222),
			SpeedKnots:     some(0),
			SpeedKmh:       some(0),
			Mode:           sentence.DifferentialMode,
		},
	},
	// Source: testdata/corpus/gpsd/GPSmap-76S.log, line 16: the 9-segment form without the Mode
	// field (added in NMEA 2.3)
	"Garmin GPSmap 76S [no Mode]": {
		input: "$GPVTG,0.0,T,10.5,M,0.0,N,0.0,K*7A",
		expected: VTG{
			Talker:         "GP",
			TrueCourse:     some(0),
			MagneticCourse: some(10.5),
			SpeedKnots:     some(0),
			SpeedKmh:       some(0),
		},
	},
	// Source: testdata/corpus/gpsd/tn200-all.log, line 16: no course before a fix, no Mode
	"TripNav TN-200 [no fix]": {
		input: "$GPVTG,,T,,M,0.000000,N,0.000000,K*4E",
		expected: VTG{
			Talker:     "GP",
			SpeedKnots: some(0),
			SpeedKmh:   some(0),
		},
	},
	// Source: testdata/corpus/gpsd/ublox-lea-5q.log, line 6: no fix, with the unit letters empty too
	"u-blox LEA-5Q [no fix]": {
		input: "$GPVTG,,,,,,,,,N*30",
		expected: VTG{
			Talker: "GP",
			Mode:   sentence.InvalidMode,
		},
	},
	// Source: testdata/corpus/gpsd/ublox-neo-m9n-nmea.log, line 13: no course while nearly stationary
	"u-blox NEO-M9N [no course]": {
		input: "$GNVTG,,T,,M,0.040,N,0.075,K,D*3E",
		expected: VTG{
			Talker:     "GN",
			SpeedKnots: some(0.04),
			SpeedKmh:   some(0.075),
			Mode:       sentence.DifferentialMode,
		},
	},
	// Source: testdata/corpus/gpsd/ublox-zed-f9p-nmea.log, line 14: no course while nearly stationary
	"u-blox ZED-F9P [no course]": {
		input: "$GNVTG,,T,,M,0.025,N,0.045,K,A*3B",
		expected: VTG{
			Talker:     "GN",
			SpeedKnots: some(0.025),
			SpeedKmh:   some(0.045),
			Mode:       sentence.AutonomousMode,
		},
	},
	// Scenario: ublox-zed-f9p-nmea.log line 14 with its checksum in lower case
	"Lower-Case Checksum": {
		input: "$GNVTG,,T,,M,0.025,N,0.045,K,A*3b",
		expected: VTG{
			Talker:     "GN",
			SpeedKnots: some(0.025),
			SpeedKmh:   some(0.045),
			Mode:       sentence.AutonomousMode,
		},
	},
	// Source: testdata/corpus/gpsd/nl2008u.log, line 53: moving, no magnetic course
	"NaviLock NL-8002U [moving]": {
		input: "$GNVTG,175.87,T,,M,6.56,N,12.1,K,A*28",
		expected: VTG{
			Talker:     "GN",
			TrueCourse: some(175.87),
			SpeedKnots: some(6.56),
			SpeedKmh:   some(12.1),
			Mode:       sentence.AutonomousMode,
		},
	},
	// Source: testdata/corpus/gpsd/navika-100-fix.log, line 8: a literal zero magnetic course
	"Navika-100": {
		input: "$GPVTG,338.51,T,0.00,M,0.068,N,0.126,K,A*24",
		expected: VTG{
			Talker:         "GP",
			TrueCourse:     some(338.51),
			MagneticCourse: some(0),
			SpeedKnots:     some(0.068),
			SpeedKmh:       some(0.126),
			Mode:           sentence.AutonomousMode,
		},
	},
	// Source: testdata/corpus/gpsd/skytraq.log, line 14: no fix (Mode "N"), yet literal zeros
	"SkyTraq S2525F8 [no fix]": {
		input: "$GPVTG,000.0,T,,M,000.0,N,000.0,K,N*02",
		expected: VTG{
			Talker:     "GP",
			TrueCourse: some(0),
			SpeedKnots: some(0),
			SpeedKmh:   some(0),
			Mode:       sentence.InvalidMode,
		},
	},
	// Source: the classic NMEA 2.0 example; the Mode field (added in NMEA 2.3) is absent
	"NMEA 2.0 [no Mode]": {
		input: "$GPVTG,054.7,T,034.4,M,005.5,N,010.2,K*48",
		expected: VTG{
			Talker:         "GP",
			TrueCourse:     some(54.7),
			MagneticCourse: some(34.4),
			SpeedKnots:     some(5.5),
			SpeedKmh:       some(10.2),
		},
	},
	// Scenario: the classic example in NMEA 2.3 form, with the Mode field
	"NMEA 2.3 [Mode]": {
		input: "$GPVTG,054.7,T,034.4,M,005.5,N,010.2,K,A*25",
		expected: VTG{
			Talker:         "GP",
			TrueCourse:     some(54.7),
			MagneticCourse: some(34.4),
			SpeedKnots:     some(5.5),
			SpeedKmh:       some(10.2),
			Mode:           sentence.AutonomousMode,
		},
	},
	// Scenario: a stationary differential fix, with literal zero speeds
	"Differential, Stationary": {
		input: "$GPVTG,309.62,T,309.65,M,0.000,N,0.000,K,D*21",
		expected: VTG{
			Talker:         "GP",
			TrueCourse:     some(309.62),
			MagneticCourse: some(309.65),
			SpeedKnots:     some(0),
			SpeedKmh:       some(0),
			Mode:           sentence.DifferentialMode,
		},
	},
	// Scenario: every value empty, with the unit letters present and no Mode
	"All Values Empty [no Mode]": {
		input: "$GPVTG,,T,,M,,N,,K*4E",
		expected: VTG{
			Talker: "GP",
		},
	},
	// Scenario: an empty Mode (zero) followed by an extra empty trailing field, which is ignored
	"Extra Empty Trailing Field": {
		input: "$GPVTG,054.7,T,034.4,M,005.5,N,010.2,K,,*48",
		expected: VTG{
			Talker:         "GP",
			TrueCourse:     some(54.7),
			MagneticCourse: some(34.4),
			SpeedKnots:     some(5.5),
			SpeedKmh:       some(10.2),
		},
	},
	// Scenario: fields after element [9] are ignored
	"Extra Trailing Fields": {
		input: withChecks("GNVTG,054.7,T,034.4,M,005.5,N,010.2,K,E,EXTRA,1"),
		expected: VTG{
			Talker:         "GN",
			TrueCourse:     some(54.7),
			MagneticCourse: some(34.4),
			SpeedKnots:     some(5.5),
			SpeedKmh:       some(10.2),
			Mode:           sentence.EstimatedMode,
		},
	},
	// Scenario: values with empty unit letters
	"Empty Unit Letters": {
		input: withChecks("GPVTG,054.7,,034.4,,005.5,,010.2,,M"),
		expected: VTG{
			Talker:         "GP",
			TrueCourse:     some(54.7),
			MagneticCourse: some(34.4),
			SpeedKnots:     some(5.5),
			SpeedKmh:       some(10.2),
			Mode:           sentence.ManualInputMode,
		},
	},
	// Scenario: a sentence entirely in lower case, with a lower-case checksum
	"Lower Case": {
		input: strings.ToLower(withChecks("gnvtg,054.7,t,034.4,m,005.5,n,010.2,k,a")),
		expected: VTG{
			Talker:         "GN",
			TrueCourse:     some(54.7),
			MagneticCourse: some(34.4),
			SpeedKnots:     some(5.5),
			SpeedKmh:       some(10.2),
			Mode:           sentence.AutonomousMode,
		},
	},
	// Scenario: both courses at their upper bound, and a high speed
	"Range Bounds [upper]": {
		input: withChecks("GPVTG,360,T,360.0,M,999.9,N,1851.8,K,S"),
		expected: VTG{
			Talker:         "GP",
			TrueCourse:     some(360),
			MagneticCourse: some(360),
			SpeedKnots:     some(999.9),
			SpeedKmh:       some(1851.8),
			Mode:           sentence.SimulatorMode,
		},
	},
	// Scenario: every value at its lower bound (literal zeros), from a BeiDou ("GB") talker
	"Range Bounds [lower]": {
		input: withChecks("GBVTG,0,T,0.0,M,0,N,.0,K,R"),
		expected: VTG{
			Talker:         "GB",
			TrueCourse:     some(0),
			MagneticCourse: some(0),
			SpeedKnots:     some(0),
			SpeedKmh:       some(0),
			Mode:           sentence.RTKMode,
		},
	},
}

type badVec struct {
	input   string
	segment int
	errMsg  string // the message without the "sentence segment [n] " prefix
}

var badTestData = map[string]badVec{
	"Wrong Type": {input: withField(0, "GPRMC"), segment: 0,
		errMsg: "must be \"??VTG\" (any talker, case insensitive) but was \"GPRMC\": unexpected sentence type"},
	"Proprietary": {input: withField(0, "PXVTG"), segment: 0,
		errMsg: "must be \"??VTG\" (any talker, case insensitive) but was \"PXVTG\": unexpected sentence type"},
	"Bad Talker": {input: withField(0, "G1VTG"), segment: 0,
		errMsg: "must be \"??VTG\" (any talker, case insensitive) but was \"G1VTG\": unexpected sentence type"},
	"Bad TrueCourse": {input: withField(1, "bad"), segment: 1,
		errMsg: "must be a decimal number but was \"bad\""},
	"TrueCourse Above 360": {input: withField(1, "360.1"), segment: 1,
		errMsg: "must be within [0, 360] but was \"360.1\""},
	"Negative TrueCourse": {input: withField(1, "-0.1"), segment: 1,
		errMsg: "must be within [0, 360] but was \"-0.1\""},
	"Bad TrueCourse Reference": {input: withField(2, "M"), segment: 2,
		errMsg: "must be \"T\" or empty but was \"M\""},
	"Bad MagneticCourse": {input: withField(3, "3.4e1"), segment: 3,
		errMsg: "must be a decimal number but was \"3.4e1\""},
	"MagneticCourse Above 360": {input: withField(3, "360.01"), segment: 3,
		errMsg: "must be within [0, 360] but was \"360.01\""},
	"Negative MagneticCourse": {input: withField(3, "-1"), segment: 3,
		errMsg: "must be within [0, 360] but was \"-1\""},
	"Bad MagneticCourse Reference": {input: withField(4, "T"), segment: 4,
		errMsg: "must be \"M\" or empty but was \"T\""},
	"Bad SpeedKnots": {input: withField(5, "NaN"), segment: 5,
		errMsg: "must be a decimal number but was \"NaN\""},
	"Negative SpeedKnots": {input: withField(5, "-0.1"), segment: 5,
		errMsg: "must be at least 0 but was \"-0.1\""},
	"Bad SpeedKnots Unit": {input: withField(6, "K"), segment: 6,
		errMsg: "must be \"N\" or empty but was \"K\""},
	"Bad SpeedKmh": {input: withField(7, "0x10"), segment: 7,
		errMsg: "must be a decimal number but was \"0x10\""},
	"Negative SpeedKmh": {input: withField(7, "-5"), segment: 7,
		errMsg: "must be at least 0 but was \"-5\""},
	"Bad SpeedKmh Unit": {input: withField(8, "N"), segment: 8,
		errMsg: "must be \"K\" or empty but was \"N\""},
	"Bad Mode": {input: withField(9, "X"), segment: 9,
		errMsg: "must be a Mode but was \"X\""},
	"Too Few Segments": {input: withChecks("GPVTG,054.7,T,034.4,M,005.5,N,010.2"), segment: 8,
		errMsg: "is missing (the sentence has 8 segments)"},
	// The legacy NMEA 1.x form without unit letters is not supported: each way it is rejected.
	"Legacy NMEA 1.x Form": {input: withChecks("GPVTG,054.7,034.4,005.5,010.2"), segment: 2,
		errMsg: "must be \"T\" or empty but was \"034.4\""},
	"Legacy NMEA 1.x Form [no magnetic course]": {input: withChecks("GPVTG,054.7,,005.5,010.2"), segment: 4,
		errMsg: "must be \"M\" or empty but was \"010.2\""},
	"Legacy NMEA 1.x Form [true course and knots only]": {input: withChecks("GPVTG,054.7,,005.5,"), segment: 5,
		errMsg: "is missing (the sentence has 5 segments)"},
	"Legacy NMEA 1.x Form [empty]": {input: withChecks("GPVTG,,,,"), segment: 5,
		errMsg: "is missing (the sentence has 5 segments)"},
}

func TestParse_goodData(t *testing.T) {
	for title, vec := range goodTestData {
		t.Run(title, func(t *testing.T) {
			actual, err := Parse(vec.input)
			if err != nil {
				t.Fatalf("parsing failed: %v", err)
			}

			if !reflect.DeepEqual(vec.expected, *actual) {
				t.Errorf("got  %+v\nwant %+v", *actual, vec.expected)
			}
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
		"Checksum Mismatch":       {input: "$GPVTG,054.7,T,034.4,M,005.5,N,010.2,K*42", want: sentence.ErrChecksumMismatch},
		"Missing Start Delimiter": {input: "GPVTG,054.7,T,034.4,M,005.5,N,010.2,K*48", want: sentence.ErrMalformedSentence},
		"Missing Checksum":        {input: "$GPVTG,054.7,T,034.4,M,005.5,N,010.2,K", want: sentence.ErrMalformedSentence},
		"Junk After Checksum":     {input: "$GPVTG,054.7,T,034.4,M,005.5,N,010.2,K*48 ", want: sentence.ErrMalformedSentence},
		"Unexpected Type":         {input: "$GPGLL,3723.2475,N,12158.3416,W,161229.487,A,A*41", want: sentence.ErrUnexpectedType},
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
			if _, err := Parse(goodTestData["NMEA 2.3 [Mode]"].input + term); err != nil {
				t.Errorf("parsing a sentence ending in %q failed: %v", term, err)
			}
		})
	}
}

func TestParse_firstErrorWins(t *testing.T) {
	tests := map[string]struct {
		input   string
		segment int
	}{
		"Unit Then Value":       {input: withChecks("GPVTG,054.7,X,bad,M,005.5,N,010.2,K,A"), segment: 2},
		"Value Then Unit":       {input: withChecks("GPVTG,054.7,T,034.4,M,-1,X,010.2,K,A"), segment: 5},
		"Unit Then Mode":        {input: withChecks("GPVTG,054.7,T,034.4,M,005.5,N,010.2,X,X"), segment: 8},
		"Value Then Everything": {input: withChecks("GPVTG,bad,X,bad,X,bad,X,bad,X,X"), segment: 1},
	}
	for title, tt := range tests {
		t.Run(title, func(t *testing.T) {
			_, err := Parse(tt.input)

			var pe *sentence.ParsingError
			if !errors.As(err, &pe) || pe.Segment != tt.segment {
				t.Errorf("expected the error for segment [%d] but got %v", tt.segment, err)
			}
		})
	}
}

func TestVTG_NMEASentence(t *testing.T) {
	var s sentence.NMEASentence = VTG{Talker: "GN"}
	if s.TalkerID() != "GN" || s.SentenceType() != "VTG" {
		t.Errorf("unexpected TalkerID %q or SentenceType %q", s.TalkerID(), s.SentenceType())
	}
}

// checkInvariants fails t if v breaks a guarantee documented on VTG.
func checkInvariants(t *testing.T, v *VTG) {
	t.Helper()

	if !nmeatest.IsTalker(v.Talker) {
		t.Errorf("invalid Talker %q", v.Talker)
	}

	inf := math.Inf(1)
	nmeatest.CheckRange(t, "TrueCourse", v.TrueCourse, 0, 360)
	nmeatest.CheckRange(t, "MagneticCourse", v.MagneticCourse, 0, 360)
	nmeatest.CheckRange(t, "SpeedKnots", v.SpeedKnots, 0, inf)
	nmeatest.CheckRange(t, "SpeedKmh", v.SpeedKmh, 0, inf)

	if v.Mode != 0 && !v.Mode.IsAMode() {
		t.Errorf("invalid Mode %d", v.Mode)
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
		"$GNVTG,175.87,T,,M,6.56,N,12.1,K,A*28",     // NMEA 2.3+, no magnetic course
		"$GPVTG,054.7,T,034.4,M,005.5,N,010.2,K*48", // NMEA 2.0: no Mode
	} {
		vtg, err := Parse(s)
		if err != nil {
			fmt.Println(err)

			continue
		}

		fmt.Printf("%s: %v kn (%v km/h), course %v degrees true", vtg.Talker, vtg.SpeedKnots, vtg.SpeedKmh, vtg.TrueCourse)

		if vtg.MagneticCourse.Valid {
			fmt.Printf(", %v degrees magnetic", vtg.MagneticCourse)
		}

		fmt.Printf(", mode %q\n", vtg.Mode)
	}
	// Output:
	// GN: 6.56 kn (12.1 km/h), course 175.87 degrees true, mode "A"
	// GP: 5.5 kn (10.2 km/h), course 54.7 degrees true, 34.4 degrees magnetic, mode "Mode(0)"
}

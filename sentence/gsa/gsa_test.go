package gsa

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
	someInt    = nmeatest.Some[int]
	withChecks = nmeatest.WithChecksum
)

// baseBody is a valid GSA sentence body (without "$" and checksum) that bad test vectors modify.
const baseBody = "GPGSA,A,3,03,22,06,19,11,14,32,01,28,18,,,1.8,0.8,1.6"

// withField returns baseBody, framed as a sentence, with element [i] replaced by v.
func withField(i int, v string) string {
	fields := strings.Split(baseBody, ",")
	fields[i] = v

	return withChecks(strings.Join(fields, ","))
}

type testVec struct {
	input    string
	expected GSA
}

var goodTestData = map[string]testVec{
	// Source: AMOD AGL3080 log AMOD_AGL3080_20121104_134730.txt, line 4: 3D fix, 10 satellites
	"AMOD AGL3080 [3D/full]": {
		input: "$GPGSA,A,3,03,22,06,19,11,14,32,01,28,18,,,1.8,0.8,1.6*3F",
		expected: GSA{
			Talker: "GP", SelectionMode: AutomaticSelectionMode, FixMode: Fix3DMode,
			PRNs: []int{3, 22, 6, 19, 11, 14, 32, 1, 28, 18},
			PDOP: some(1.8), HDOP: some(0.8), VDOP: some(1.6),
		},
	},
	// Source: the same log, line 50: 3D fix, 8 satellites
	"AMOD AGL3080 [3D/sparse]": {
		input: "$GPGSA,A,3,03,22,06,19,14,32,28,18,,,,,2.1,1.0,1.8*33",
		expected: GSA{
			Talker: "GP", SelectionMode: AutomaticSelectionMode, FixMode: Fix3DMode,
			PRNs: []int{3, 22, 6, 19, 14, 32, 28, 18},
			PDOP: some(2.1), HDOP: some(1.0), VDOP: some(1.8),
		},
	},
	// Source: the same log, line 186: 2D fix, 3 satellites, degraded DOP
	"AMOD AGL3080 [2D/degraded]": {
		input: "$GPGSA,A,2,03,32,18,,,,,,,,,,3.1,2.9,1.0*30",
		expected: GSA{
			Talker: "GP", SelectionMode: AutomaticSelectionMode, FixMode: Fix2DMode,
			PRNs: []int{3, 32, 18},
			PDOP: some(3.1), HDOP: some(2.9), VDOP: some(1.0),
		},
	},
	// Source: the same log, line 190: signal lost; the receiver still reports a 2D fix, with all
	// slots empty and every DOP at its sentinel value 50.0
	"AMOD AGL3080 [lost/sentinel]": {
		input: "$GPGSA,A,2,,,,,,,,,,,,,50.0,50.0,50.0*06",
		expected: GSA{
			Talker: "GP", SelectionMode: AutomaticSelectionMode, FixMode: Fix2DMode,
			PDOP: some(50), HDOP: some(50), VDOP: some(50),
		},
	},
	// Source: u-blox receivers before the first fix
	"u-blox [no fix]": {
		input: "$GPGSA,A,1,,,,,,,,,,,,,99.99,99.99,99.99*30",
		expected: GSA{
			Talker: "GP", SelectionMode: AutomaticSelectionMode, FixMode: NoFixMode,
			PDOP: some(99.99), HDOP: some(99.99), VDOP: some(99.99),
		},
	},
	// Scenario: no fix, with the DOP fields left empty (absent, not zero)
	"No Fix [empty DOP]": {
		input:    "$GPGSA,A,1,,,,,,,,,,,,,,,*1E",
		expected: GSA{Talker: "GP", SelectionMode: AutomaticSelectionMode, FixMode: NoFixMode},
	},
	// Scenario: manual selection, every slot used, a gap-free list
	"Manual Selection [all 12]": {
		input: "$GPGSA,M,3,01,02,03,04,05,06,07,08,09,10,11,12,2.5,1.5,2.0*3C",
		expected: GSA{
			Talker: "GP", SelectionMode: ManualSelectionMode, FixMode: Fix3DMode,
			PRNs: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12},
			PDOP: some(2.5), HDOP: some(1.5), VDOP: some(2.0),
		},
	},
	// Scenario: an SBAS satellite (WAAS PRN 135) and a gap between used slots
	"SBAS PRN and Gap": {
		input: "$GPGSA,A,3,04,05,,09,12,24,135,,,,,,2.5,1.3,2.1*0E",
		expected: GSA{
			Talker: "GP", SelectionMode: AutomaticSelectionMode, FixMode: Fix3DMode,
			PRNs: []int{4, 5, 9, 12, 24, 135},
			PDOP: some(2.5), HDOP: some(1.3), VDOP: some(2.1),
		},
	},
	// Scenario: NMEA 4.10 multi-GNSS output; the system ID (element [18]) identifies GPS
	"NMEA 4.10 [GN talker, system ID]": {
		input: withChecks("GNGSA,A,3,13,15,18,20,23,24,29,,,,,,1.32,0.68,1.13,1"),
		expected: GSA{
			Talker: "GN", SelectionMode: AutomaticSelectionMode, FixMode: Fix3DMode,
			PRNs: []int{13, 15, 18, 20, 23, 24, 29},
			PDOP: some(1.32), HDOP: some(0.68), VDOP: some(1.13), SystemID: someInt(1),
		},
	},
	// Scenario: range bounds and literal zero DOPs, all in lower case
	"Range Bounds": {
		input: strings.ToLower(withChecks("bdgsa,a,3,1,999,,,,,,,,,,,0,0.0,0.00,f")),
		expected: GSA{
			Talker: "BD", SelectionMode: AutomaticSelectionMode, FixMode: Fix3DMode,
			PRNs: []int{1, 999},
			PDOP: some(0), HDOP: some(0), VDOP: some(0), SystemID: someInt(15),
		},
	},
	// Scenario: system ID 0, which some Trimble receivers send for QZSS
	"SystemID Zero": {
		input: withChecks("GNGSA,A,3,193,,,,,,,,,,,,1.0,1.0,1.0,0"),
		expected: GSA{
			Talker: "GN", SelectionMode: AutomaticSelectionMode, FixMode: Fix3DMode,
			PRNs: []int{193},
			PDOP: some(1.0), HDOP: some(1.0), VDOP: some(1.0), SystemID: someInt(0),
		},
	},
	// Source: testdata/corpus/gpsd/ch-4701.log:10. 30 segments: 24 PRN slots, then the DOPs.
	"NAVIOR-24 CH-4701 [24 PRN slots]": {
		input: "$GPGSA,A,3,23,13,07,25,,,,,,,,,,,,,,,,,,,,,09.2,07.2,05.7*0D",
		expected: GSA{
			Talker: "GP", SelectionMode: AutomaticSelectionMode, FixMode: Fix3DMode,
			PRNs: []int{23, 13, 7, 25},
			PDOP: some(9.2), HDOP: some(7.2), VDOP: some(5.7),
		},
	},
	// Scenario: extra fields after the system ID are ignored, even integers that could be DOPs
	"Extra Fields After SystemID": {
		input: withChecks("GNGSA,A,3,01,02,,,,,,,,,,,2,1,1,1,9"),
		expected: GSA{
			Talker: "GN", SelectionMode: AutomaticSelectionMode, FixMode: Fix3DMode,
			PRNs: []int{1, 2},
			PDOP: some(2), HDOP: some(1), VDOP: some(1), SystemID: someInt(1),
		},
	},
	// Scenario: 29 elements is not the 24-slot form: the standard layout, with extras ignored
	"29 Elements": {
		input: withChecks("GPGSA,A,3,01,02,,,,,,,,,,,1.5,0.9,1.2,,,,,,,,,,"),
		expected: GSA{
			Talker: "GP", SelectionMode: AutomaticSelectionMode, FixMode: Fix3DMode,
			PRNs: []int{1, 2},
			PDOP: some(1.5), HDOP: some(0.9), VDOP: some(1.2),
		},
	},
	// Scenario: the 24-slot form with more than 12 satellites
	"24 PRN Slots, 15 Satellites": {
		input: withChecks("GPGSA,A,3,01,02,03,04,05,06,07,08,09,10,11,12,13,14,15,,,,,,,,,,1.0,2.0,3.0"),
		expected: GSA{
			Talker: "GP", SelectionMode: AutomaticSelectionMode, FixMode: Fix3DMode,
			PRNs: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
			PDOP: some(1.0), HDOP: some(2.0), VDOP: some(3.0),
		},
	},
	// Source: testdata/corpus/gpsd/beidou-bd.log:59. SiRF TriG sends a decimal number as element
	// [18], which is not a system ID.
	"AtlasVI SiRF TriG [decimal element 18]": {
		input: "$GPGSA,A,3,25,32,,,,,,,,,,,5.1,1.3,4.9,3.3*3D",
		expected: GSA{
			Talker: "GP", SelectionMode: AutomaticSelectionMode, FixMode: Fix3DMode,
			PRNs: []int{25, 32},
			PDOP: some(5.1), HDOP: some(1.3), VDOP: some(4.9),
		},
	},
	// Source: testdata/corpus/gpsd/beidou-bd.log:60. The same from the "BD" (BeiDou) talker.
	"AtlasVI SiRF TriG [BD talker]": {
		input: "$BDGSA,A,3,02,03,04,,,,,,,,,,5.1,1.3,4.9,3.3*2F",
		expected: GSA{
			Talker: "BD", SelectionMode: AutomaticSelectionMode, FixMode: Fix3DMode,
			PRNs: []int{2, 3, 4},
			PDOP: some(5.1), HDOP: some(1.3), VDOP: some(4.9),
		},
	},
}

type badVec struct {
	input   string
	segment int
	errMsg  string // the message without the "sentence segment [n] " prefix
}

var badTestData = map[string]badVec{
	"Wrong Type": {input: withField(0, "GAAAA"), segment: 0,
		errMsg: "must be \"??GSA\" (any talker, case insensitive) but was \"GAAAA\": unexpected sentence type"},
	"Bad SelectionMode": {input: withField(1, "X"), segment: 1,
		errMsg: "must be a SelectionMode but was \"X\""},
	"Bad FixMode": {input: withField(2, "bad"), segment: 2,
		errMsg: "must be a FixMode but was \"bad\""},
	"FixMode Out of Range": {input: withField(2, "4"), segment: 2,
		errMsg: "must be a FixMode but was \"4\""},
	"Bad PRN": {input: withField(3, "bad"), segment: 3,
		errMsg: "must be an integer but was \"bad\""},
	"Zero PRN": {input: withField(14, "0"), segment: 14,
		errMsg: "must be at least 1 but was \"0\""},
	"Negative PRN": {input: withField(5, "-3"), segment: 5,
		errMsg: "must be at least 1 but was \"-3\""},
	"Bad PDOP": {input: withField(15, "bad"), segment: 15,
		errMsg: "must be a decimal number but was \"bad\""},
	"Negative HDOP": {input: withField(16, "-0.8"), segment: 16,
		errMsg: "must be at least 0 but was \"-0.8\""},
	"Bad VDOP": {input: withField(17, "Inf"), segment: 17,
		errMsg: "must be a decimal number but was \"Inf\""},
	"Bad SystemID": {input: withChecks(baseBody + ",X"), segment: 18,
		errMsg: "must be a hexadecimal digit but was \"X\""},
	"Negative Decimal Element 18": {input: withChecks(baseBody + ",-1.2"), segment: 18,
		errMsg: "must be at least 0 but was \"-1.2\""},
	"Bad Decimal Element 18": {input: withChecks(baseBody + ",1.2.3"), segment: 18,
		errMsg: "must be a decimal number but was \"1.2.3\""},
	"Bad PRN in Long Form": {
		input:   withChecks("GPGSA,A,3,23,13,x,25,,,,,,,,,,,,,,,,,,,,,09.2,07.2,05.7"),
		segment: 5, errMsg: "must be an integer but was \"x\""},
	"Bad VDOP in Long Form": {
		input:   withChecks("GPGSA,A,3,23,13,07,25,,,,,,,,,,,,,,,,,,,,,09.2,07.2,-1"),
		segment: 29, errMsg: "must be at least 0 but was \"-1\""},
	"SystemID of Two Digits": {input: withChecks(baseBody + ",10"), segment: 18,
		errMsg: "must be a hexadecimal digit but was \"10\""},
	"Too Few Segments": {input: withChecks("GPGSA,A,3,03,22,06,19,11,14,32,01,28,18,,,1.8,0.8"), segment: 17,
		errMsg: "is missing (the sentence has 17 segments)"},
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
		"Checksum Mismatch":       {input: "$GPGSA,A,3,03,22,06,19,11,14,32,01,28,18,,,1.8,0.8,1.6*00", want: sentence.ErrChecksumMismatch},
		"Missing Start Delimiter": {input: "GPGSA,A,3,03,22,06,19,11,14,32,01,28,18,,,1.8,0.8,1.6*3F", want: sentence.ErrMalformedSentence},
		"Missing Checksum":        {input: "$GPGSA,A,3,03,22,06,19,11,14,32,01,28,18,,,1.8,0.8,1.6", want: sentence.ErrMalformedSentence},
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
			if _, err := Parse(goodTestData["AMOD AGL3080 [3D/full]"].input + term); err != nil {
				t.Errorf("parsing a sentence ending in %q failed: %v", term, err)
			}
		})
	}
}

func TestParse_firstErrorWins(t *testing.T) {
	_, err := Parse(withChecks("GPGSA,X,9,abc,22,,,,,,,,,,,bad,bad,bad"))

	var pe *sentence.ParsingError
	if !errors.As(err, &pe) || pe.Segment != 1 {
		t.Errorf("expected the error for segment [1] but got %v", err)
	}
}

func TestGSA_NMEASentence(t *testing.T) {
	var s sentence.NMEASentence = GSA{Talker: "GN"}
	if s.TalkerID() != "GN" || s.SentenceType() != "GSA" {
		t.Errorf("unexpected TalkerID %q or SentenceType %q", s.TalkerID(), s.SentenceType())
	}
}

// checkInvariants fails t if g breaks a guarantee documented on GSA.
func checkInvariants(t *testing.T, g *GSA) {
	t.Helper()

	if !nmeatest.IsTalker(g.Talker) {
		t.Errorf("invalid Talker %q", g.Talker)
	}

	nmeatest.CheckEnum(t, "SelectionMode", g.SelectionMode)
	nmeatest.CheckEnum(t, "FixMode", g.FixMode)

	if !validPRNs(g.PRNs) {
		t.Errorf("invalid PRNs %#v", g.PRNs)
	}

	if len(g.PRNs) > 12 && g.SystemID.Valid {
		t.Errorf("%d PRNs (the long form) with a SystemID %v", len(g.PRNs), g.SystemID)
	}

	inf := math.Inf(1)
	nmeatest.CheckRange(t, "PDOP", g.PDOP, 0, inf)
	nmeatest.CheckRange(t, "HDOP", g.HDOP, 0, inf)
	nmeatest.CheckRange(t, "VDOP", g.VDOP, 0, inf)
	nmeatest.CheckRange(t, "SystemID", g.SystemID, 0, 15)
}

// validPRNs reports whether ids is nil or holds 1 to 12 IDs, each at least 1.
func validPRNs(ids []int) bool {
	if ids != nil && len(ids) == 0 {
		return false
	}

	for _, id := range ids {
		if id < 1 {
			return false
		}
	}

	return true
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
	gsa, err := Parse("$GNGSA,A,3,80,71,73,79,69,,,,,,,,1.83,1.09,1.47,2*09")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Printf("%s fix using %d satellites %v of system %v\n", gsa.FixMode, len(gsa.PRNs), gsa.PRNs, gsa.SystemID)
	fmt.Printf("PDOP %v, HDOP %v, VDOP %v\n", gsa.PDOP, gsa.HDOP, gsa.VDOP)
	// Output:
	// 3 fix using 5 satellites [80 71 73 79 69] of system 2
	// PDOP 1.83, HDOP 1.09, VDOP 1.47
}

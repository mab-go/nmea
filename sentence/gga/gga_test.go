package gga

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

func at(h, m, s, ms int) sentence.Optional[sentence.NMEATime] {
	return nmeatest.Some(sentence.NMEATime{Hour: h, Minute: m, Second: s, Millisecond: ms})
}

// baseBody is a valid GGA sentence body (without "$" and checksum) that bad test vectors modify.
const baseBody = "GPGGA,123519,4807.038,N,01131.000,E,1,08,0.9,545.4,M,46.9,M,,"

// withField returns baseBody, framed as a sentence, with element [i] replaced by v.
func withField(i int, v string) string {
	fields := strings.Split(baseBody, ",")
	fields[i] = v

	return withChecks(strings.Join(fields, ","))
}

type testVec struct {
	input    string
	expected GGA
}

var goodTestData = map[string]testVec{
	// Scenario: synthetic output of an NMEA generator, with literal zero altitude and geoid height
	"NMEA Generator": {
		input: "$GPGGA,174800.864,4002.741,N,07618.550,W,1,12,1.0,0.0,M,0.0,M,,*70",
		expected: GGA{
			Talker:      "GP",
			FixTime:     at(17, 48, 0, 864),
			Latitude:    some(40 + 2.741/60),
			Longitude:   some(-(76 + 18.55/60)),
			FixQuality:  GPSFixQuality,
			SatCount:    someInt(12),
			HDOP:        some(1.0),
			Altitude:    some(0),
			GeoidHeight: some(0),
		},
	},
	// Scenario: a Garmin G12 (v 4.57) sentence from http://www.gpsinformation.org/dale/nmea.htm#stream,
	// with DGPS fields added
	"Garmin G12 with DGPS Fields": {
		input: "$GPGGA,183730,3907.356,N,12102.482,W,1,05,1.6,646.4,M,-24.1,M,300,123*76",
		expected: GGA{
			Talker:        "GP",
			FixTime:       at(18, 37, 30, 0),
			Latitude:      some(39 + 7.356/60),
			Longitude:     some(-(121 + 2.482/60)),
			FixQuality:    GPSFixQuality,
			SatCount:      someInt(5),
			HDOP:          some(1.6),
			Altitude:      some(646.4),
			GeoidHeight:   some(-24.1),
			DGPSUpdateAge: some(300),
			DGPSStationID: someInt(123),
		},
	},
	// Source: http://www.gpsinformation.org/dale/nmea.htm#stream
	"Garmin eTrex Summit": {
		input: "$GPGGA,002454,3553.5295,N,13938.6570,E,1,05,2.2,18.3,M,39.0,M,,*7F",
		expected: GGA{
			Talker:      "GP",
			FixTime:     at(0, 24, 54, 0),
			Latitude:    some(35 + 53.5295/60),
			Longitude:   some(139 + 38.657/60),
			FixQuality:  GPSFixQuality,
			SatCount:    someInt(5),
			HDOP:        some(2.2),
			Altitude:    some(18.3),
			GeoidHeight: some(39),
		},
	},
	// Source: http://www.gpsinformation.org/dale/nmea.htm#stream (no geoid height)
	"Magellan 315 (simulation mode)": {
		input: "$GPGGA,104715.20,5100.2111,N,00500.0006,E,1,04,2.0,-0047,M,,,,*39",
		expected: GGA{
			Talker:     "GP",
			FixTime:    at(10, 47, 15, 200),
			Latitude:   some(51 + 0.2111/60),
			Longitude:  some(5 + 0.0006/60),
			FixQuality: GPSFixQuality,
			SatCount:   someInt(4),
			HDOP:       some(2.0),
			Altitude:   some(-47),
		},
	},
	// Scenario: the u-blox no-fix format before the time is known (no time, no position)
	"u-blox format [no fix]": {
		input: "$GPGGA,,,,,,0,00,99.99,,,,,,*48",
		expected: GGA{
			Talker:     "GP",
			FixQuality: InvalidFixQuality,
			SatCount:   someInt(0),
			HDOP:       some(99.99),
		},
	},
	// Source: testdata/corpus/gpsd/ublox-lea-5q.log:7. Once the time is known but before a fix.
	"u-blox LEA-5Q [no fix, time known]": {
		input: "$GPGGA,001901.00,,,,,0,00,99.99,,,,,,*6F",
		expected: GGA{
			Talker:     "GP",
			FixTime:    at(0, 19, 1, 0),
			FixQuality: InvalidFixQuality,
			SatCount:   someInt(0),
			HDOP:       some(99.99),
		},
	},
	// Source: testdata/corpus/gpsd/cat-ms352.log:7. A differential fix with a station ID of 0.
	"Caterpillar MS352 [DGPS]": {
		input: "$GPGGA,113938.50,3842.86006889,N,11705.43645510,W,2,09,1.5,1864.182,M,-44.296,M,1.4,0000*45",
		expected: GGA{
			Talker:        "GP",
			FixTime:       at(11, 39, 38, 500),
			Latitude:      some(38 + 42.86006889/60),
			Longitude:     some(-(117 + 5.43645510/60)),
			FixQuality:    DGPSFixQuality,
			SatCount:      someInt(9),
			HDOP:          some(1.5),
			Altitude:      some(1864.182),
			GeoidHeight:   some(-44.296),
			DGPSUpdateAge: some(1.4),
			DGPSStationID: someInt(0),
		},
	},
	// Source: testdata/corpus/gpsd/skytraq-PX1172RH_DS.log:12. A float RTK fix.
	"SkyTraq PX1172RH_DS [float RTK]": {
		input: "$GPGGA,003832.000,4404.1271062,N,12118.8438377,W,5,14,0.8,1127.630,M,-20.300,M,1.000,0000*74",
		expected: GGA{
			Talker:        "GP",
			FixTime:       at(0, 38, 32, 0),
			Latitude:      some(44 + 4.1271062/60),
			Longitude:     some(-(121 + 18.8438377/60)),
			FixQuality:    FloatRTKFixQuality,
			SatCount:      someInt(14),
			HDOP:          some(0.8),
			Altitude:      some(1127.630),
			GeoidHeight:   some(-20.300),
			DGPSUpdateAge: some(1.0),
			DGPSStationID: someInt(0),
		},
	},
	// Source: testdata/corpus/gpsd/nl2008u.log:27. A multi-GNSS ("GN") talker.
	"NaviLock NL-8002U [GN talker]": {
		input: "$GNGGA,091232.000,4813.0535,N,00824.8697,E,1,12,0.7,765.8,M,47.4,M,,0000*45",
		expected: GGA{
			Talker:        "GN",
			FixTime:       at(9, 12, 32, 0),
			Latitude:      some(48 + 13.0535/60),
			Longitude:     some(8 + 24.8697/60),
			FixQuality:    GPSFixQuality,
			SatCount:      someInt(12),
			HDOP:          some(0.7),
			Altitude:      some(765.8),
			GeoidHeight:   some(47.4),
			DGPSStationID: someInt(0),
		},
	},
	// Source: testdata/corpus/gpsd/saab-r4.log:11. Only 14 segments: element [14] is omitted.
	"Saab R4 [14 segments]": {
		input: "$GPGGA,130711,5012.790800,N,00806.879600,W,2,,,,,,,*6A",
		expected: GGA{
			Talker:     "GP",
			FixTime:    at(13, 7, 11, 0),
			Latitude:   some(50 + 12.7908/60),
			Longitude:  some(-(8 + 6.8796/60)),
			FixQuality: DGPSFixQuality,
		},
	},
	// Source: testdata/corpus/gpsd/mtk-3301.log:24. The placeholder position of an MTK receiver
	// before its first fix: "8960.000000,N" is 89 degrees 60 minutes, i.e. 90 degrees north.
	"MTK-3301 [placeholder position]": {
		input: "$GPGGA,235946.005,8960.000000,N,00000.000000,E,0,0,,137.000,M,13.000,M,,*49",
		expected: GGA{
			Talker:      "GP",
			FixTime:     at(23, 59, 46, 5),
			Latitude:    some(90),
			Longitude:   some(0),
			FixQuality:  InvalidFixQuality,
			SatCount:    someInt(0),
			Altitude:    some(137),
			GeoidHeight: some(13),
		},
	},
	// Source: testdata/corpus/gpsd/beidou-bd.log:17. No fix, a unit without an altitude, and an
	// extra empty trailing field.
	"AtlasVI SiRF TriG [no fix, extra field]": {
		input: "$GNGGA,074150.799,,,,,0,00,,,M,0.0,M,,0000,*64",
		expected: GGA{
			Talker:        "GN",
			FixTime:       at(7, 41, 50, 799),
			FixQuality:    InvalidFixQuality,
			SatCount:      someInt(0),
			GeoidHeight:   some(0),
			DGPSStationID: someInt(0),
		},
	},
	// Scenario: the classic GGA example from a multi-GNSS ("GN") talker
	"GN talker": {
		input: withChecks("GNGGA,123519,4807.038,N,01131.000,E,1,08,0.9,545.4,M,46.9,M,,"),
		expected: GGA{
			Talker:      "GN",
			FixTime:     at(12, 35, 19, 0),
			Latitude:    some(48 + 7.038/60),
			Longitude:   some(11 + 31.0/60),
			FixQuality:  GPSFixQuality,
			SatCount:    someInt(8),
			HDOP:        some(0.9),
			Altitude:    some(545.4),
			GeoidHeight: some(46.9),
		},
	},
	// Scenario: a sentence entirely in lower case, with a lower-case checksum
	"Lower Case": {
		input: strings.ToLower(withChecks("gpgga,002454,3553.5295,n,13938.6570,e,1,05,2.2,18.3,m,39.0,m,,")),
		expected: GGA{
			Talker:      "GP",
			FixTime:     at(0, 24, 54, 0),
			Latitude:    some(35 + 53.5295/60),
			Longitude:   some(139 + 38.657/60),
			FixQuality:  GPSFixQuality,
			SatCount:    someInt(5),
			HDOP:        some(2.2),
			Altitude:    some(18.3),
			GeoidHeight: some(39),
		},
	},
	// Scenario: every range at a bound, and literal zeros (present, not absent)
	"Range Bounds": {
		input: withChecks("GPGGA,000000,9000.000,S,18000.000,W,8,00,0.0,-0.5,M,-0.5,M,0,4095"),
		expected: GGA{
			Talker:        "GP",
			FixTime:       at(0, 0, 0, 0),
			Latitude:      some(-90),
			Longitude:     some(-180),
			FixQuality:    SimulationFixQuality,
			SatCount:      someInt(0),
			HDOP:          some(0),
			Altitude:      some(-0.5),
			GeoidHeight:   some(-0.5),
			DGPSUpdateAge: some(0),
			DGPSStationID: someInt(4095),
		},
	},
	// Scenario: fields after element [14] are ignored; units may be empty
	"Extra Trailing Fields": {
		input: withChecks("GPGGA,123519,4807.038,N,01131.000,E,2,08,0.9,545.4,,46.9,,1.5,0042,EXTRA,1"),
		expected: GGA{
			Talker:        "GP",
			FixTime:       at(12, 35, 19, 0),
			Latitude:      some(48 + 7.038/60),
			Longitude:     some(11 + 31.0/60),
			FixQuality:    DGPSFixQuality,
			SatCount:      someInt(8),
			HDOP:          some(0.9),
			Altitude:      some(545.4),
			GeoidHeight:   some(46.9),
			DGPSUpdateAge: some(1.5),
			DGPSStationID: someInt(42),
		},
	},
}

type badVec struct {
	input   string
	segment int
	errMsg  string // the message without the "sentence segment [n] " prefix
}

var badTestData = map[string]badVec{
	"Wrong Type": {input: withField(0, "GPGLL"), segment: 0,
		errMsg: "must be \"??GGA\" (any talker, case insensitive) but was \"GPGLL\": unexpected sentence type"},
	"Proprietary": {input: withField(0, "PXGGA"), segment: 0,
		errMsg: "must be \"??GGA\" (any talker, case insensitive) but was \"PXGGA\": unexpected sentence type"},
	"Bad FixTime": {input: withField(1, "bad"), segment: 1,
		errMsg: "must be a time in hhmmss.sss format but was \"bad\": integer part must be 5 or 6 digits"},
	"FixTime Out of Range": {input: withField(1, "250000"), segment: 1,
		errMsg: "must be a time in hhmmss.sss format but was \"250000\": hour 25 out of range [0, 23]"},
	"Bad Latitude": {input: withField(2, "bad"), segment: 2,
		errMsg: "must be an angle in ddmm.mmmm format but was \"bad\""},
	"Negative Latitude": {input: withField(2, "-4807.038"), segment: 2,
		errMsg: "must be an angle in ddmm.mmmm format but was \"-4807.038\""},
	"Latitude Minutes": {input: withField(2, "4860.500"), segment: 2,
		errMsg: "must have at most 60 minutes but was \"4860.500\""},
	"Latitude Above 90": {input: withField(2, "9000.001"), segment: 2,
		errMsg: "must be at most 90 degrees but was \"9000.001\""},
	"Latitude Without Value": {input: withField(2, ""), segment: 2,
		errMsg: "must not be empty when segment [3] is \"N\""},
	"Latitude Without Hemisphere": {input: withField(3, ""), segment: 3,
		errMsg: "must not be empty when segment [2] is \"4807.038\""},
	"Bad NorthSouth": {input: withField(3, "X"), segment: 3,
		errMsg: "must be \"N\" or \"S\" but was \"X\""},
	"Bad Longitude": {input: withField(4, "bad"), segment: 4,
		errMsg: "must be an angle in dddmm.mmmm format but was \"bad\""},
	"Longitude Above 180": {input: withField(4, "18000.001"), segment: 4,
		errMsg: "must be at most 180 degrees but was \"18000.001\""},
	"Longitude Without Hemisphere": {input: withField(5, ""), segment: 5,
		errMsg: "must not be empty when segment [4] is \"01131.000\""},
	"Bad EastWest": {input: withField(5, "X"), segment: 5,
		errMsg: "must be \"E\" or \"W\" but was \"X\""},
	"Bad FixQuality": {input: withField(6, "bad"), segment: 6,
		errMsg: "must be a FixQuality but was \"bad\""},
	"FixQuality Out of Range": {input: withField(6, "9"), segment: 6,
		errMsg: "must be a FixQuality but was \"9\""},
	"Bad SatCount": {input: withField(7, "bad"), segment: 7,
		errMsg: "must be an integer but was \"bad\""},
	"Negative SatCount": {input: withField(7, "-1"), segment: 7,
		errMsg: "must be at least 0 but was \"-1\""},
	"Bad HDOP": {input: withField(8, "bad"), segment: 8,
		errMsg: "must be a decimal number but was \"bad\""},
	"Negative HDOP": {input: withField(8, "-0.1"), segment: 8,
		errMsg: "must be at least 0 but was \"-0.1\""},
	"Bad Altitude": {input: withField(9, "bad"), segment: 9,
		errMsg: "must be a decimal number but was \"bad\""},
	"Bad Altitude Unit": {input: withField(10, "F"), segment: 10,
		errMsg: "must be \"M\" or empty but was \"F\""},
	"Bad GeoidHeight": {input: withField(11, "NaN"), segment: 11,
		errMsg: "must be a decimal number but was \"NaN\""},
	"Bad GeoidHeight Unit": {input: withField(12, "F"), segment: 12,
		errMsg: "must be \"M\" or empty but was \"F\""},
	"Bad DGPSUpdateAge": {input: withField(13, "bad"), segment: 13,
		errMsg: "must be a decimal number but was \"bad\""},
	"Negative DGPSUpdateAge": {input: withField(13, "-1"), segment: 13,
		errMsg: "must be at least 0 but was \"-1\""},
	"Bad DGPSStationID": {input: withField(14, "bad"), segment: 14,
		errMsg: "must be an integer but was \"bad\""},
	"DGPSStationID Above 4095": {input: withField(14, "4096"), segment: 14,
		errMsg: "must be within [0, 4095] but was \"4096\""},
	"Negative DGPSStationID": {input: withField(14, "-1"), segment: 14,
		errMsg: "must be within [0, 4095] but was \"-1\""},
	"Too Few Segments for DGPSUpdateAge": {input: withChecks("GPGGA,123519,4807.038,N,01131.000,E,1,08,0.9,545.4,M,46.9,M"),
		segment: 13, errMsg: "is missing (the sentence has 13 segments)"},
	"Too Few Segments": {input: withChecks("GPGGA,123519,4807.038,N"), segment: 4,
		errMsg: "is missing (the sentence has 4 segments)"},
}

// assertGGA fails t unless got equals want, comparing coordinates to within
// nmeatest.CoordinateTolerance.
func assertGGA(t *testing.T, want, got GGA) {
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

			assertGGA(t, vec.expected, *actual)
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
		"Checksum Mismatch":       {input: "$GPGGA,174800.864,4002.741,N,07618.550,W,1,12,1.0,0.0,M,0.0,M,,*42", want: sentence.ErrChecksumMismatch},
		"Missing Start Delimiter": {input: "GPGGA,174800.864,4002.741,N,07618.550,W,1,12,1.0,0.0,M,0.0,M,,*70", want: sentence.ErrMalformedSentence},
		"Missing Checksum":        {input: "$GPGGA,174800.864,4002.741,N,07618.550,W,1,12,1.0,0.0,M,0.0,M,,", want: sentence.ErrMalformedSentence},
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
			if _, err := Parse(goodTestData["NMEA Generator"].input + term); err != nil {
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
		"Hemisphere Then Enum": {input: withChecks("GPGGA,123519,4807.038,X,01131.000,E,9,08,0.9,545.4,M,46.9,M,,"), segment: 3},
		"Enum Then Float":      {input: withChecks("GPGGA,123519,4807.038,N,01131.000,E,9,08,bad,545.4,M,46.9,M,,"), segment: 6},
		"Float Then Unit":      {input: withChecks("GPGGA,123519,4807.038,N,01131.000,E,1,08,0.9,bad,F,46.9,M,,"), segment: 9},
		"Time Then Everything": {input: withChecks("GPGGA,bad,bad,X,bad,X,9,bad,bad,bad,F,bad,F,bad,bad"), segment: 1},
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

func TestGGA_NMEASentence(t *testing.T) {
	var s sentence.NMEASentence = GGA{Talker: "GN"}
	if s.TalkerID() != "GN" || s.SentenceType() != "GGA" {
		t.Errorf("unexpected TalkerID %q or SentenceType %q", s.TalkerID(), s.SentenceType())
	}
}

// checkInvariants fails t if g breaks a guarantee documented on GGA.
func checkInvariants(t *testing.T, g *GGA) {
	t.Helper()

	if !nmeatest.IsTalker(g.Talker) {
		t.Errorf("invalid Talker %q", g.Talker)
	}

	inf := math.Inf(1)
	nmeatest.CheckTime(t, "FixTime", g.FixTime)
	nmeatest.CheckRange(t, "Latitude", g.Latitude, -90, 90)
	nmeatest.CheckRange(t, "Longitude", g.Longitude, -180, 180)
	nmeatest.CheckRange(t, "SatCount", g.SatCount, 0, math.MaxInt)
	nmeatest.CheckRange(t, "HDOP", g.HDOP, 0, inf)
	nmeatest.CheckRange(t, "Altitude", g.Altitude, -inf, inf)
	nmeatest.CheckRange(t, "GeoidHeight", g.GeoidHeight, -inf, inf)
	nmeatest.CheckRange(t, "DGPSUpdateAge", g.DGPSUpdateAge, 0, inf)
	nmeatest.CheckRange(t, "DGPSStationID", g.DGPSStationID, 0, 4095)

	nmeatest.CheckEnum(t, "FixQuality", g.FixQuality)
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
	gga, err := Parse("$GNGGA,092725.00,4717.11399,N,00833.91590,E,1,08,1.01,499.6,M,48.0,M,,*45")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Printf("talker %s, %v fix at %v UTC\n", gga.Talker, gga.FixQuality, gga.FixTime)
	fmt.Printf("position %.6f, %.6f, altitude %v m\n", gga.Latitude.V, gga.Longitude.V, gga.Altitude)
	fmt.Printf("DGPS station: %q (present: %v)\n", gga.DGPSStationID, gga.DGPSStationID.Valid)
	// Output:
	// talker GN, 1 fix at 092725.000 UTC
	// position 47.285233, 8.565265, altitude 499.6 m
	// DGPS station: "" (present: false)
}

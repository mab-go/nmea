package gsv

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
	someInt    = nmeatest.Some[int]
	withChecks = nmeatest.WithChecksum
)

// none marks an absent elevation, azimuth, or SNR in a call to sat.
const none = -1

// sat returns a SatelliteInfo; an elevation, azimuth, or SNR of none means the value is absent.
func sat(id, elevation, azimuth, snr int) SatelliteInfo {
	opt := func(v int) sentence.Optional[int] {
		if v == none {
			return sentence.Optional[int]{}
		}

		return someInt(v)
	}

	return SatelliteInfo{ID: id, Elevation: opt(elevation), Azimuth: opt(azimuth), SNR: opt(snr)}
}

// baseBody is a valid GSV sentence body (without "$" and checksum), with 4 satellite blocks and no
// signal ID, that bad test vectors modify. It is garmin38.log line 18 of the test corpus.
const baseBody = "GPGSV,2,1,08,03,23,224,38,09,06,037,00,11,17,314,41,14,75,015,44"

// withField returns baseBody, framed as a sentence, with element [i] replaced by v.
func withField(i int, v string) string {
	fields := strings.Split(baseBody, ",")
	fields[i] = v

	return withChecks(strings.Join(fields, ","))
}

type testVec struct {
	input    string
	expected GSV
}

var goodTestData = map[string]testVec{
	// Source: testdata/corpus/gpsd/ublox-lea-5q.log, line 9 (NMEA 2.3): no satellites in view,
	// no blocks
	"u-blox LEA-5Q [no satellites]": {
		input:    "$GPGSV,1,1,00*79",
		expected: GSV{Talker: "GP", TotalMessages: 1, MessageNumber: 1, SatellitesInView: 0},
	},
	// Source: testdata/corpus/gpsd/quectel-lc29h.log, line 41 (NMEA 4.10+): no QZSS satellites in
	// view, no blocks, but a signal ID
	"Quectel LC29H [no satellites, signal ID]": {
		input:    "$GQGSV,1,1,00,1*65",
		expected: GSV{Talker: "GQ", TotalMessages: 1, MessageNumber: 1, SatellitesInView: 0, SignalID: someInt(1)},
	},
	// Source: testdata/corpus/gpsd/garmin38.log, line 18 (NMEA 2.0): 4 blocks, no signal ID, a
	// literal zero SNR
	"Garmin 38 [4 satellites]": {
		input: "$GPGSV,2,1,08,03,23,224,38,09,06,037,00,11,17,314,41,14,75,015,44*72",
		expected: GSV{
			Talker: "GP", TotalMessages: 2, MessageNumber: 1, SatellitesInView: 8,
			Satellites: []SatelliteInfo{sat(3, 23, 224, 38), sat(9, 6, 37, 0), sat(11, 17, 314, 41), sat(14, 75, 15, 44)},
		},
	},
	// Source: testdata/corpus/gpsd/GPSmap-76S.log, line 12 (NMEA 2.3): 2 blocks, no signal ID
	"Garmin GPSmap 76S [2 satellites]": {
		input: "$GPGSV,3,3,10,24,06,166,35,28,09,271,36*7D",
		expected: GSV{
			Talker: "GP", TotalMessages: 3, MessageNumber: 3, SatellitesInView: 10,
			Satellites: []SatelliteInfo{sat(24, 6, 166, 35), sat(28, 9, 271, 36)},
		},
	},
	// Source: testdata/corpus/gpsd/oncore.log, line 10: 1 satellite followed by 3 empty blocks,
	// which are skipped
	"Motorola Oncore GT+ [empty blocks]": {
		input: "$GPGSV,3,3,09,27,39,195,15,,,,,,,,,,,,*46",
		expected: GSV{
			Talker: "GP", TotalMessages: 3, MessageNumber: 3, SatellitesInView: 9,
			Satellites: []SatelliteInfo{sat(27, 39, 195, 15)},
		},
	},
	// Source: testdata/corpus/gpsd/tn200-all.log, line 45: elevation 90 and azimuth 0 (range
	// bounds), literal zero SNRs, and an untracked satellite
	"Rayming TN-200 [elevation 90, azimuth 0]": {
		input: "$GPGSV,3,1,12,01,90,000,00,13,77,000,00,08,71,000,,22,65,000,00*7F",
		expected: GSV{
			Talker: "GP", TotalMessages: 3, MessageNumber: 1, SatellitesInView: 12,
			Satellites: []SatelliteInfo{sat(1, 90, 0, 0), sat(13, 77, 0, 0), sat(8, 71, 0, none), sat(22, 65, 0, 0)},
		},
	},
	// Source: testdata/corpus/gpsd/nl2008u.log, line 30 (u-blox 8, NMEA 4.10): 4 blocks and a
	// literal zero signal ID
	"NaviLock NL-8002U [4 satellites, signal ID 0]": {
		input: "$GPGSV,3,1,12,07,06,336,17,08,05,281,25,10,51,291,39,16,70,279,37,0*69",
		expected: GSV{
			Talker: "GP", TotalMessages: 3, MessageNumber: 1, SatellitesInView: 12,
			Satellites: []SatelliteInfo{sat(7, 6, 336, 17), sat(8, 5, 281, 25), sat(10, 51, 291, 39), sat(16, 70, 279, 37)},
			SignalID:   someInt(0),
		},
	},
	// Source: testdata/corpus/gpsd/nl2008u.log, line 35: GLONASS IDs, azimuth 359 (a range bound),
	// and an untracked satellite
	"NaviLock NL-8002U [GLONASS, 3 satellites]": {
		input: "$GLGSV,3,3,11,86,68,359,45,87,30,276,45,94,68,359,,0*45",
		expected: GSV{
			Talker: "GL", TotalMessages: 3, MessageNumber: 3, SatellitesInView: 11,
			Satellites: []SatelliteInfo{sat(86, 68, 359, 45), sat(87, 30, 276, 45), sat(94, 68, 359, none)},
			SignalID:   someInt(0),
		},
	},
	// Source: testdata/corpus/gpsd/skytraq-PX1172RH_DS.log, line 44: 1 Galileo satellite and a
	// signal ID
	"SkyTraq PX1172RH_DS [Galileo, 1 satellite]": {
		input: "$GAGSV,2,2,05,10,35,053,44,2*42",
		expected: GSV{
			Talker: "GA", TotalMessages: 2, MessageNumber: 2, SatellitesInView: 5,
			Satellites: []SatelliteInfo{sat(10, 35, 53, 44)},
			SignalID:   someInt(2),
		},
	},
	// Source: testdata/corpus/gpsd/skytraq-PX1172RH_DS.log, line 36: 2 untracked satellites and a
	// signal ID
	"SkyTraq PX1172RH_DS [2 satellites, signal ID]": {
		input: "$GPGSV,3,3,10,18,11,233,,06,09,052,,1*66",
		expected: GSV{
			Talker: "GP", TotalMessages: 3, MessageNumber: 3, SatellitesInView: 10,
			Satellites: []SatelliteInfo{sat(18, 11, 233, none), sat(6, 9, 52, none)},
			SignalID:   someInt(1),
		},
	},
	// Source: testdata/corpus/gpsd/ublox-zed-f9p-nmea.log, line 43: BeiDou, with an empty signal ID
	// (absent)
	"u-blox ZED-F9P [BeiDou, empty signal ID]": {
		input: "$GBGSV,3,3,10,21,41,301,,22,82,135,,*4F",
		expected: GSV{
			Talker: "GB", TotalMessages: 3, MessageNumber: 3, SatellitesInView: 10,
			Satellites: []SatelliteInfo{sat(21, 41, 301, none), sat(22, 82, 135, none)},
		},
	},
	// Source: testdata/corpus/gpsd/quectel-lc29h.log, line 31: a tracked GLONASS satellite whose
	// position is unknown
	"Quectel LC29H [unknown position]": {
		input: "$GLGSV,3,3,09,83,,,21,1*79",
		expected: GSV{
			Talker: "GL", TotalMessages: 3, MessageNumber: 3, SatellitesInView: 9,
			Satellites: []SatelliteInfo{sat(83, none, none, 21)},
			SignalID:   someInt(1),
		},
	},
	// Source: testdata/corpus/gpsd/quectelLC79D-1.log, line 16: Galileo IDs above 100
	"Quectel LC79D [IDs above 100]": {
		input: "$GAGSV,2,1,04,103,35,240,43,136,20,167,40,6*72",
		expected: GSV{
			Talker: "GA", TotalMessages: 2, MessageNumber: 1, SatellitesInView: 4,
			Satellites: []SatelliteInfo{sat(103, 35, 240, 43), sat(136, 20, 167, 40)},
			SignalID:   someInt(6),
		},
	},
	// Source: testdata/corpus/gpsd/navika-100-fix.log, line 13: literal zero elevations
	"Navika-100 [elevation 0]": {
		input: "$GPGSV,3,3,12,08,03,037,,05,00,245,,01,17,085,,20,00,287,19,1*63",
		expected: GSV{
			Talker: "GP", TotalMessages: 3, MessageNumber: 3, SatellitesInView: 12,
			Satellites: []SatelliteInfo{sat(8, 3, 37, none), sat(5, 0, 245, none), sat(1, 17, 85, none), sat(20, 0, 287, 19)},
			SignalID:   someInt(1),
		},
	},
	// Source: gpsd test/daemon/ublox-zed-f9r.log, line 40 (u-blox ZED-F9R, firmware HPS 1.30), at
	// the gpsd commit that testdata/corpus/README.md names (BSD-2-Clause); the log is not in the
	// corpus. Signal ID "B" (hexadecimal 11) is BeiDou B2I.
	"u-blox ZED-F9R [BeiDou, signal ID B]": {
		input: "$GBGSV,1,1,04,09,22,048,13,20,15,298,09,25,43,063,08,32,69,319,11,B*02",
		expected: GSV{
			Talker: "GB", TotalMessages: 1, MessageNumber: 1, SatellitesInView: 4,
			Satellites: []SatelliteInfo{sat(9, 22, 48, 13), sat(20, 15, 298, 9), sat(25, 43, 63, 8), sat(32, 69, 319, 11)},
			SignalID:   someInt(11),
		},
	},
	// Source: gpsd test/daemon/st-teseo-liv4f.log, line 336 (ST Teseo LIV4F), at the same gpsd
	// commit, without the doubled "$" with which that log starts every line (the checksum is the
	// original): 2 satellites, 2 empty blocks, and signal ID "B"
	"ST Teseo LIV4F [BeiDou, empty blocks, signal ID B]": {
		input: "$BDGSV,2,2,06,38,11,027,23,43,09,259,23,,,,,,,,,B*0E",
		expected: GSV{
			Talker: "BD", TotalMessages: 2, MessageNumber: 2, SatellitesInView: 6,
			Satellites: []SatelliteInfo{sat(38, 11, 27, 23), sat(43, 9, 259, 23)},
			SignalID:   someInt(11),
		},
	},
	// Scenario: 1 block and no signal ID (8 segments), a shape the corpus lacks
	"1 Satellite": {
		input: withChecks("GPGSV,1,1,01,32,45,180,30"),
		expected: GSV{
			Talker: "GP", TotalMessages: 1, MessageNumber: 1, SatellitesInView: 1,
			Satellites: []SatelliteInfo{sat(32, 45, 180, 30)},
		},
	},
	// Scenario: 3 blocks and no signal ID (16 segments), a shape the corpus lacks; the last block
	// has only an ID
	"3 Satellites [ID only]": {
		input: withChecks("GLGSV,1,1,03,65,10,010,20,66,20,020,,67,,,"),
		expected: GSV{
			Talker: "GL", TotalMessages: 1, MessageNumber: 1, SatellitesInView: 3,
			Satellites: []SatelliteInfo{sat(65, 10, 10, 20), sat(66, 20, 20, none), sat(67, none, none, none)},
		},
	},
	// Scenario: an empty block between two satellites is skipped
	"Empty Block Between Satellites": {
		input: withChecks("GPGSV,1,1,02,05,10,100,20,,,,,07,20,200,30,1"),
		expected: GSV{
			Talker: "GP", TotalMessages: 1, MessageNumber: 1, SatellitesInView: 2,
			Satellites: []SatelliteInfo{sat(5, 10, 100, 20), sat(7, 20, 200, 30)},
			SignalID:   someInt(1),
		},
	},
	// Scenario: only empty blocks, so Satellites is nil
	"Only Empty Blocks": {
		input:    withChecks("GPGSV,1,1,00,,,,,,,,"),
		expected: GSV{Talker: "GP", TotalMessages: 1, MessageNumber: 1, SatellitesInView: 0},
	},
	// Scenario: SBAS and QZSS IDs (there is no upper bound on IDs)
	"SBAS and QZSS IDs": {
		input: withChecks("GPGSV,1,1,04,120,30,200,40,158,31,201,41,193,60,100,45,202,10,050,20"),
		expected: GSV{
			Talker: "GP", TotalMessages: 1, MessageNumber: 1, SatellitesInView: 4,
			Satellites: []SatelliteInfo{sat(120, 30, 200, 40), sat(158, 31, 201, 41), sat(193, 60, 100, 45), sat(202, 10, 50, 20)},
		},
	},
	// Source: testdata/corpus/gpsd/quectel-eg25-g.log:857. The fourth block has an elevation and
	// azimuth but no ID, so it is skipped.
	"Quectel EG25-G [block without ID]": {
		input: "$GLGSV,2,2,08,81,11,130,17,68,38,195,16,70,10,331,,,56,279,,1*7A",
		expected: GSV{
			Talker: "GL", TotalMessages: 2, MessageNumber: 2, SatellitesInView: 8,
			Satellites: []SatelliteInfo{sat(81, 11, 130, 17), sat(68, 38, 195, 16), sat(70, 10, 331, none)},
			SignalID:   someInt(1),
		},
	},
	// Scenario: a block with only an SNR and no ID is skipped
	"Block Without ID [only SNR present]": {
		input:    withChecks("GPGSV,1,1,01,,,,30"),
		expected: GSV{Talker: "GP", TotalMessages: 1, MessageNumber: 1, SatellitesInView: 1},
	},
	// Scenario: every range at a bound, and literal zeros (present, not absent)
	"Range Bounds": {
		input: withChecks("GNGSV,99,99,99,1,0,0,0,999,90,359,99,0001,00,000,00,F"),
		expected: GSV{
			Talker: "GN", TotalMessages: 99, MessageNumber: 99, SatellitesInView: 99,
			Satellites: []SatelliteInfo{sat(1, 0, 0, 0), sat(999, 90, 359, 99), sat(1, 0, 0, 0)},
			SignalID:   someInt(15),
		},
	},
	// Scenario: the lowest hexadecimal signal ID, "A" (10)
	"Hexadecimal SignalID A": {
		input:    withChecks("GPGSV,1,1,00,A"),
		expected: GSV{Talker: "GP", TotalMessages: 1, MessageNumber: 1, SatellitesInView: 0, SignalID: someInt(10)},
	},
	// Scenario: the highest hexadecimal signal ID, in lower case: "f" (15)
	"Hexadecimal SignalID f [lower case]": {
		input: withChecks("GQGSV,1,1,01,193,60,100,45,f"),
		expected: GSV{
			Talker: "GQ", TotalMessages: 1, MessageNumber: 1, SatellitesInView: 1,
			Satellites: []SatelliteInfo{sat(193, 60, 100, 45)},
			SignalID:   someInt(15),
		},
	},
	// Scenario: a sentence entirely in lower case, with a lower-case checksum ("*5c")
	"Lower Case": {
		input: strings.ToLower(withChecks("bdgsv,1,1,01,201,45,180,30,1")),
		expected: GSV{
			Talker: "BD", TotalMessages: 1, MessageNumber: 1, SatellitesInView: 1,
			Satellites: []SatelliteInfo{sat(201, 45, 180, 30)},
			SignalID:   someInt(1),
		},
	},
}

type badVec struct {
	input   string
	segment int
	errMsg  string // the message without the "sentence segment [n] " prefix
}

var badTestData = map[string]badVec{
	"Wrong Type": {input: withField(0, "GPGSA"), segment: 0,
		errMsg: "must be \"??GSV\" (any talker, case insensitive) but was \"GPGSA\": unexpected sentence type"},
	"Proprietary": {input: withField(0, "PXGSV"), segment: 0,
		errMsg: "must be \"??GSV\" (any talker, case insensitive) but was \"PXGSV\": unexpected sentence type"},
	"Empty TotalMessages": {input: withField(1, ""), segment: 1,
		errMsg: "must not be empty"},
	"Bad TotalMessages": {input: withField(1, "two"), segment: 1,
		errMsg: "must be an integer but was \"two\""},
	"Zero TotalMessages": {input: withField(1, "0"), segment: 1,
		errMsg: "must be within [1, 99] but was \"0\""},
	"TotalMessages Above 99": {input: withField(1, "100"), segment: 1,
		errMsg: "must be within [1, 99] but was \"100\""},
	"Empty MessageNumber": {input: withField(2, ""), segment: 2,
		errMsg: "must not be empty"},
	"Bad MessageNumber": {input: withField(2, "1.0"), segment: 2,
		errMsg: "must be an integer but was \"1.0\""},
	"Zero MessageNumber": {input: withField(2, "0"), segment: 2,
		errMsg: "must be within [1, 2] but was \"0\""},
	"MessageNumber Above TotalMessages": {input: withField(2, "3"), segment: 2,
		errMsg: "must be within [1, 2] but was \"3\""},
	"Empty SatellitesInView": {input: withField(3, ""), segment: 3,
		errMsg: "must not be empty"},
	"Bad SatellitesInView": {input: withField(3, "0x08"), segment: 3,
		errMsg: "must be an integer but was \"0x08\""},
	"Negative SatellitesInView": {input: withField(3, "-1"), segment: 3,
		errMsg: "must be at least 0 but was \"-1\""},
	"Bad ID": {input: withField(4, "G3"), segment: 4,
		errMsg: "must be an integer but was \"G3\""},
	"Zero ID": {input: withField(8, "0"), segment: 8,
		errMsg: "must be at least 1 but was \"0\""},
	"Negative ID": {input: withField(16, "-14"), segment: 16,
		errMsg: "must be at least 1 but was \"-14\""},
	"Bad Elevation in Block Without ID": {input: withChecks("GPGSV,2,1,08,03,23,224,38,09,06,037,00,,91,314,41,14,75,015,44"), segment: 13,
		errMsg: "must be within [0, 90] but was \"91\""},
	"Bad SNR in Block Without ID": {input: withChecks("GPGSV,1,1,01,,,,x"), segment: 7,
		errMsg: "must be an integer but was \"x\""},
	"Bad Elevation": {input: withField(5, "2.5"), segment: 5,
		errMsg: "must be an integer but was \"2.5\""},
	"Negative Elevation": {input: withField(9, "-1"), segment: 9,
		errMsg: "must be within [0, 90] but was \"-1\""},
	"Elevation Above 90": {input: withField(13, "91"), segment: 13,
		errMsg: "must be within [0, 90] but was \"91\""},
	"Bad Azimuth": {input: withField(6, "NaN"), segment: 6,
		errMsg: "must be an integer but was \"NaN\""},
	"Negative Azimuth": {input: withField(10, "-1"), segment: 10,
		errMsg: "must be within [0, 359] but was \"-1\""},
	"Azimuth 360": {input: withField(14, "360"), segment: 14,
		errMsg: "must be within [0, 359] but was \"360\""},
	"Bad SNR": {input: withField(7, "4x"), segment: 7,
		errMsg: "must be an integer but was \"4x\""},
	"Negative SNR": {input: withField(11, "-1"), segment: 11,
		errMsg: "must be within [0, 99] but was \"-1\""},
	"SNR Above 99": {input: withField(19, "100"), segment: 19,
		errMsg: "must be within [0, 99] but was \"100\""},
	"Bad SignalID": {input: withChecks(baseBody + ",1.5"), segment: 20,
		errMsg: "must be a hexadecimal digit but was \"1.5\""},
	"SignalID Not a Hexadecimal Digit": {input: withChecks(baseBody + ",G"), segment: 20,
		errMsg: "must be a hexadecimal digit but was \"G\""},
	"SignalID Two Hexadecimal Digits": {input: withChecks(baseBody + ",0B"), segment: 20,
		errMsg: "must be a hexadecimal digit but was \"0B\""},
	"SignalID Hexadecimal Prefix": {input: withChecks(baseBody + ",0xB"), segment: 20,
		errMsg: "must be a hexadecimal digit but was \"0xB\""},
	"Negative SignalID": {input: withChecks(baseBody + ",-1"), segment: 20,
		errMsg: "must be a hexadecimal digit but was \"-1\""},
	"Decimal SignalID": {input: withChecks("GPGSV,1,1,00,10"), segment: 4,
		errMsg: "must be a hexadecimal digit but was \"10\""},
	"SignalID Above 15": {input: withChecks(baseBody + ",16"), segment: 20,
		errMsg: "must be a hexadecimal digit but was \"16\""},
	// Source: testdata/corpus/gpsd/gp-320fw-2019-04-07-coldboot.log, line 77: bytes dropped on the
	// wire, but with a matching checksum
	"Partial Block [GPS-320FW, 2 segments]": {input: "$GPGSV,3,3,12,2,40,16,00,090,*72", segment: 8,
		errMsg: "must start a satellite block of 4 segments, but only 2 segments remain"},
	"Partial Block [3 segments]": {input: withChecks("GPGSV,1,1,02,01,10,100,20,02,20,"), segment: 8,
		errMsg: "must start a satellite block of 4 segments, but only 3 segments remain"},
	"Partial Block [no complete block]": {input: withChecks("GPGSV,1,1,01,01,10"), segment: 4,
		errMsg: "must start a satellite block of 4 segments, but only 2 segments remain"},
	"Extra Field After SignalID": {input: withChecks(baseBody + ",1,EXTRA"), segment: 20,
		errMsg: "must not start a fifth satellite block: a GSV sentence lists at most 4 satellites"},
	"Fifth Block": {input: withChecks(baseBody + ",17,10,100,20"), segment: 20,
		errMsg: "must not start a fifth satellite block: a GSV sentence lists at most 4 satellites"},
	"Fifth Block and SignalID": {input: withChecks(baseBody + ",17,10,100,20,1"), segment: 20,
		errMsg: "must not start a fifth satellite block: a GSV sentence lists at most 4 satellites"},
	"Too Few Segments": {input: withChecks("GPGSV,1,1"), segment: 3,
		errMsg: "is missing (the sentence has 3 segments)"},
	"Address Only": {input: withChecks("GPGSV"), segment: 1,
		errMsg: "is missing (the sentence has 1 segments)"},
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
		"Checksum Mismatch":       {input: "$GPGSV,3,3,10,24,06,166,35,28,09,271,36*7E", want: sentence.ErrChecksumMismatch},
		"Missing Start Delimiter": {input: "GPGSV,3,3,10,24,06,166,35,28,09,271,36*7D", want: sentence.ErrMalformedSentence},
		"Missing Checksum":        {input: "$GPGSV,3,3,10,24,06,166,35,28,09,271,36", want: sentence.ErrMalformedSentence},
		"Unexpected Type":         {input: "$GPGSA,A,3,03,22,06,19,11,14,32,01,28,18,,,1.8,0.8,1.6*3F", want: sentence.ErrUnexpectedType},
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
			if _, err := Parse(goodTestData["Garmin 38 [4 satellites]"].input + term); err != nil {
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
		"Header Then Everything":    {input: withChecks("GPGSV,0,5,-1,0,91,360,100,,1,,,x"), segment: 1},
		"MessageNumber Then Block":  {input: withChecks("GPGSV,2,3,08,0,23,224,38"), segment: 2},
		"No ID, Then Bad Elevation": {input: withChecks("GPGSV,1,1,01,,91,360,"), segment: 5},
		"Block Then Partial Block":  {input: withChecks("GPGSV,1,1,02,01,91,100,20,02,20"), segment: 5},
		"Bad Block Then Fifth":      {input: withChecks("GPGSV,2,1,08,03,23,224,38,09,06,037,00,11,17,314,41,14,75,015,999,17,10,100,20"), segment: 19},
		"Block Then SignalID":       {input: withChecks("GPGSV,1,1,01,01,10,100,999,X"), segment: 7},
		"Block Then Hex SignalID":   {input: withChecks("GPGSV,1,1,01,01,10,100,999,B"), segment: 7},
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

// TestParse_oneCharacterSignalID checks every printable character (other than the delimiters) as
// a signal ID: the digits and the hexadecimal letters A to F, in either case, parse; nothing else
// does.
func TestParse_oneCharacterSignalID(t *testing.T) {
	for c := byte(' '); c <= '~'; c++ {
		if strings.IndexByte(",*$!", c) >= 0 {
			continue
		}

		want := oneCharacterSignalID(c)
		g, err := Parse(withChecks("GPGSV,1,1,00," + string(c)))

		switch {
		case want >= 0 && (err != nil || g.SignalID != someInt(want)):
			t.Errorf("signal ID %q should be %d but got %+v, %v", c, want, g, err)
		case want < 0 && err == nil:
			t.Errorf("signal ID %q should be an error but got %+v", c, g)
		case want < 0 && err.Error() != fmt.Sprintf("sentence segment [4] must be a hexadecimal digit but was %q", string(c)):
			t.Errorf("signal ID %q gave an unexpected error: %v", c, err)
		}
	}
}

// oneCharacterSignalID returns the value of the one-character signal ID c, or -1 if c is not a
// valid signal ID.
func oneCharacterSignalID(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	default:
		return -1
	}
}

func TestParse_maxID(t *testing.T) {
	g, err := Parse(withChecks(fmt.Sprintf("GPGSV,1,1,01,%d,,,", math.MaxInt)))
	if err != nil || len(g.Satellites) != 1 || g.Satellites[0].ID != math.MaxInt {
		t.Errorf("an ID of math.MaxInt should parse (IDs have no upper bound) but got %+v, %v", g, err)
	}
}

func TestGSV_NMEASentence(t *testing.T) {
	var s sentence.NMEASentence = GSV{Talker: "GL"}
	if s.TalkerID() != "GL" || s.SentenceType() != "GSV" {
		t.Errorf("unexpected TalkerID %q or SentenceType %q", s.TalkerID(), s.SentenceType())
	}
}

// checkInvariants fails t if g breaks a guarantee documented on GSV or SatelliteInfo.
func checkInvariants(t *testing.T, g *GSV) {
	t.Helper()

	if !nmeatest.IsTalker(g.Talker) {
		t.Errorf("invalid Talker %q", g.Talker)
	}

	if g.TotalMessages < 1 || g.TotalMessages > 99 {
		t.Errorf("TotalMessages = %d is outside [1, 99]", g.TotalMessages)
	}

	if g.MessageNumber < 1 || g.MessageNumber > g.TotalMessages {
		t.Errorf("MessageNumber = %d is outside [1, TotalMessages = %d]", g.MessageNumber, g.TotalMessages)
	}

	if g.SatellitesInView < 0 {
		t.Errorf("SatellitesInView = %d is negative", g.SatellitesInView)
	}

	nmeatest.CheckRange(t, "SignalID", g.SignalID, 0, 15)
	checkSatellites(t, g.Satellites)
}

// checkSatellites fails t if sats is empty but not nil, holds more than 4 satellites, or holds a
// satellite that breaks a guarantee documented on SatelliteInfo.
func checkSatellites(t *testing.T, sats []SatelliteInfo) {
	t.Helper()

	if (sats != nil && len(sats) == 0) || len(sats) > 4 {
		t.Errorf("Satellites should be nil or hold 1 to 4 satellites but was %#v", sats)
	}

	for i, s := range sats {
		if s.ID < 1 {
			t.Errorf("Satellites[%d].ID = %d is less than 1", i, s.ID)
		}

		nmeatest.CheckRange(t, fmt.Sprintf("Satellites[%d].Elevation", i), s.Elevation, 0, 90)
		nmeatest.CheckRange(t, fmt.Sprintf("Satellites[%d].Azimuth", i), s.Azimuth, 0, 359)
		nmeatest.CheckRange(t, fmt.Sprintf("Satellites[%d].SNR", i), s.SNR, 0, 99)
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

// ExampleParse parses a group of GSV sentences (testdata/corpus/gpsd/quectel-lc29h.log, lines 32
// and 33) and combines their satellites, which is left to the caller.
func ExampleParse() {
	group := []string{
		"$GAGSV,2,1,06,02,60,061,46,07,59,273,46,11,09,045,21,29,17,317,42,7*7D",
		"$GAGSV,2,2,06,30,62,236,48,36,,,23,7*4D",
	}

	var satellites []SatelliteInfo

	for _, s := range group {
		gsv, err := Parse(s)
		if err != nil {
			fmt.Println(err)

			return
		}

		satellites = append(satellites, gsv.Satellites...)
		if gsv.MessageNumber < gsv.TotalMessages {
			continue
		}

		fmt.Printf("%s: %d satellites in view, signal ID %v\n", gsv.Talker, gsv.SatellitesInView, gsv.SignalID)

		for _, sat := range satellites {
			position := "position unknown"
			if sat.Elevation.Valid && sat.Azimuth.Valid {
				position = fmt.Sprintf("elevation %2d, azimuth %3d", sat.Elevation.V, sat.Azimuth.V)
			}

			fmt.Printf("ID %2d: %s, SNR %v dB-Hz\n", sat.ID, position, sat.SNR)
		}
	}
	// Output:
	// GA: 6 satellites in view, signal ID 7
	// ID  2: elevation 60, azimuth  61, SNR 46 dB-Hz
	// ID  7: elevation 59, azimuth 273, SNR 46 dB-Hz
	// ID 11: elevation  9, azimuth  45, SNR 21 dB-Hz
	// ID 29: elevation 17, azimuth 317, SNR 42 dB-Hz
	// ID 30: elevation 62, azimuth 236, SNR 48 dB-Hz
	// ID 36: position unknown, SNR 23 dB-Hz
}

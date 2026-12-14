package rmc

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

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

func on(day, month, year int) sentence.Optional[sentence.NMEADate] {
	return nmeatest.Some(sentence.NMEADate{Day: day, Month: month, Year: year})
}

// baseBody is a valid RMC sentence body (without "$" and checksum), with every field present, that
// bad test vectors modify.
const baseBody = "GPRMC,161229.487,A,3723.2475,N,12158.3416,W,0.13,309.62,120598,015.5,E,A,V"

// withField returns baseBody, framed as a sentence, with element [i] replaced by v.
func withField(i int, v string) string {
	fields := strings.Split(baseBody, ",")
	fields[i] = v

	return withChecks(strings.Join(fields, ","))
}

type testVec struct {
	input    string
	expected RMC
}

var goodTestData = map[string]testVec{
	// Source: issue #20; the example in SiRF's NMEA Reference Manual. NMEA 2.0 (12 segments), no
	// magnetic variation.
	"SiRF [NMEA 2.0]": {
		input: "$GPRMC,161229.487,A,3723.2475,N,12158.3416,W,0.13,309.62,120598,,*10",
		expected: RMC{
			Talker:     "GP",
			FixTime:    at(16, 12, 29, 487),
			DataStatus: sentence.ValidDataStatus,
			Latitude:   some(37 + 23.2475/60),
			Longitude:  some(-(121 + 58.3416/60)),
			SpeedKnots: some(0.13),
			Course:     some(309.62),
			Date:       on(12, 5, 98),
		},
	},
	// Source: testdata/corpus/gpsd/garmin38.log:14. NMEA 2.0, easterly magnetic variation.
	"Garmin 38 [NMEA 2.0]": {
		input: "$GPRMC,142216,A,3348.452,N,11821.143,W,000.0,353.6,081002,013.8,E*66",
		expected: RMC{
			Talker:            "GP",
			FixTime:           at(14, 22, 16, 0),
			DataStatus:        sentence.ValidDataStatus,
			Latitude:          some(33 + 48.452/60),
			Longitude:         some(-(118 + 21.143/60)),
			SpeedKnots:        some(0),
			Course:            some(353.6),
			Date:              on(8, 10, 2),
			MagneticVariation: some(13.8),
		},
	},
	// Source: testdata/corpus/gpsd/magellan315.log:10. NMEA 2.0, westerly magnetic variation
	// written "01." (a trailing decimal point).
	"Magellan 315 [NMEA 2.0]": {
		input: "$GPRMC,120824.76,A,3908.8199,N,00023.0832,W,00.0,000.0,130305,01.,W*62",
		expected: RMC{
			Talker:            "GP",
			FixTime:           at(12, 8, 24, 760),
			DataStatus:        sentence.ValidDataStatus,
			Latitude:          some(39 + 8.8199/60),
			Longitude:         some(-(23.0832 / 60)),
			SpeedKnots:        some(0),
			Course:            some(0),
			Date:              on(13, 3, 5),
			MagneticVariation: some(-1),
		},
	},
	// Source: testdata/corpus/gpsd/garmin17n.log:10. NMEA 2.3 (13 segments), differential mode.
	"Garmin 17N [NMEA 2.3]": {
		input: "$GPRMC,093802,A,5213.1439,N,02100.6511,E,000.0,226.0,160305,004.2,E,D*15",
		expected: RMC{
			Talker:            "GP",
			FixTime:           at(9, 38, 2, 0),
			DataStatus:        sentence.ValidDataStatus,
			Latitude:          some(52 + 13.1439/60),
			Longitude:         some(21 + 0.6511/60),
			SpeedKnots:        some(0),
			Course:            some(226),
			Date:              on(16, 3, 5),
			MagneticVariation: some(4.2),
			Mode:              sentence.DifferentialMode,
		},
	},
	// Source: testdata/corpus/gpsd/GPSmap-76S.log:6. NMEA 2.3 in simulator mode: a position with
	// status V.
	"Garmin GPSmap 76S [simulator]": {
		input: "$GPRMC,125106,V,3854.5087,N,07726.4523,W,0.0,0.0,241011,10.5,W,S*28",
		expected: RMC{
			Talker:            "GP",
			FixTime:           at(12, 51, 6, 0),
			DataStatus:        sentence.InvalidDataStatus,
			Latitude:          some(38 + 54.5087/60),
			Longitude:         some(-(77 + 26.4523/60)),
			SpeedKnots:        some(0),
			Course:            some(0),
			Date:              on(24, 10, 11),
			MagneticVariation: some(-10.5),
			Mode:              sentence.SimulatorMode,
		},
	},
	// Source: testdata/corpus/gpsd/ublox-lea-5q.log:12. NMEA 2.3 before the first fix: only the
	// time and date are known.
	"u-blox LEA-5Q [no fix]": {
		input: "$GPRMC,001902.00,V,,,,,,,020211,,,N*77",
		expected: RMC{
			Talker:     "GP",
			FixTime:    at(0, 19, 2, 0),
			DataStatus: sentence.InvalidDataStatus,
			Date:       on(2, 2, 11),
			Mode:       sentence.InvalidMode,
		},
	},
	// Source: testdata/corpus/gpsd/skytraq.log:13. NMEA 2.3 before the first fix, with literal
	// zeros (present, not absent) for the position, speed, and course.
	"SkyTraq S2525F8 [no fix, zeros]": {
		input: "$GPRMC,212406.000,V,0000.0000000,N,00000.0000000,E,000.0,000.0,280316,,,N*7B",
		expected: RMC{
			Talker:     "GP",
			FixTime:    at(21, 24, 6, 0),
			DataStatus: sentence.InvalidDataStatus,
			Latitude:   some(0),
			Longitude:  some(0),
			SpeedKnots: some(0),
			Course:     some(0),
			Date:       on(28, 3, 16),
			Mode:       sentence.InvalidMode,
		},
	},
	// Source: testdata/corpus/gpsd/nl2008u.log:25. NMEA 4.10 (14 segments) from a "GN" talker,
	// with literal zero speed and course.
	"NaviLock NL-8002U [NMEA 4.10]": {
		input: "$GNRMC,091232.000,A,4813.0535,N,00824.8697,E,0.00,0.00,101015,,,A,V*06",
		expected: RMC{
			Talker:     "GN",
			FixTime:    at(9, 12, 32, 0),
			DataStatus: sentence.ValidDataStatus,
			Latitude:   some(48 + 13.0535/60),
			Longitude:  some(8 + 24.8697/60),
			SpeedKnots: some(0),
			Course:     some(0),
			Date:       on(10, 10, 15),
			Mode:       sentence.AutonomousMode,
			NavStatus:  InvalidNavStatus,
		},
	},
	// Source: testdata/corpus/gpsd/nl2008u.log:52. NMEA 4.10 while moving (ExampleParse uses it too).
	"NaviLock NL-8002U [moving]": {
		input: "$GNRMC,091503.000,A,4813.0509,N,00824.8699,E,6.56,175.87,101015,,,A,V*0B",
		expected: RMC{
			Talker:     "GN",
			FixTime:    at(9, 15, 3, 0),
			DataStatus: sentence.ValidDataStatus,
			Latitude:   some(48 + 13.0509/60),
			Longitude:  some(8 + 24.8699/60),
			SpeedKnots: some(6.56),
			Course:     some(175.87),
			Date:       on(10, 10, 15),
			Mode:       sentence.AutonomousMode,
			NavStatus:  InvalidNavStatus,
		},
	},
	// Source: testdata/corpus/gpsd/navika-100-fix.log:7. NMEA 4.10 with a literal zero magnetic
	// variation ("0.00,E").
	"Navika-100 [NMEA 4.10, zero variation]": {
		input: "$GPRMC,223251.00,A,3757.92653,N,12231.94543,W,0.068,338.51,210416,0.00,E,A,V*5B",
		expected: RMC{
			Talker:            "GP",
			FixTime:           at(22, 32, 51, 0),
			DataStatus:        sentence.ValidDataStatus,
			Latitude:          some(37 + 57.92653/60),
			Longitude:         some(-(122 + 31.94543/60)),
			SpeedKnots:        some(0.068),
			Course:            some(338.51),
			Date:              on(21, 4, 16),
			MagneticVariation: some(0),
			Mode:              sentence.AutonomousMode,
			NavStatus:         InvalidNavStatus,
		},
	},
	// Source: testdata/corpus/gpsd/ublox-zed-f9p-nmea.log:13. NMEA 4.10 in the southern hemisphere,
	// with no course.
	"u-blox ZED-F9P [south, no course]": {
		input: "$GNRMC,003956.00,A,4552.65403,S,17030.00668,E,0.025,,120419,,,A,V*07",
		expected: RMC{
			Talker:     "GN",
			FixTime:    at(0, 39, 56, 0),
			DataStatus: sentence.ValidDataStatus,
			Latitude:   some(-(45 + 52.65403/60)),
			Longitude:  some(170 + 30.00668/60),
			SpeedKnots: some(0.025),
			Date:       on(12, 4, 19),
			Mode:       sentence.AutonomousMode,
			NavStatus:  InvalidNavStatus,
		},
	},
	// Source: testdata/corpus/gpsd/skytraq-PX1172RH_DS.log:18. NMEA 4.10 float RTK fix.
	"SkyTraq PX1172RH [float RTK]": {
		input: "$GNRMC,003832.000,A,4404.1271062,N,12118.8438377,W,000.0,171.0,290322,,,F,V*10",
		expected: RMC{
			Talker:     "GN",
			FixTime:    at(0, 38, 32, 0),
			DataStatus: sentence.ValidDataStatus,
			Latitude:   some(44 + 4.1271062/60),
			Longitude:  some(-(121 + 18.8438377/60)),
			SpeedKnots: some(0),
			Course:     some(171),
			Date:       on(29, 3, 22),
			Mode:       sentence.FloatRTKMode,
			NavStatus:  InvalidNavStatus,
		},
	},
	// Source: testdata/corpus/gpsd/unicore-um621.log:592. NMEA 4.10 after losing the fix: the last
	// position is kept, but speed and course are empty.
	"Unicore UM621 [fix lost]": {
		input: "$GNRMC,000706.00,V,4404.12938,N,12118.84590,W,,,090624,,,N,V*36",
		expected: RMC{
			Talker:     "GN",
			FixTime:    at(0, 7, 6, 0),
			DataStatus: sentence.InvalidDataStatus,
			Latitude:   some(44 + 4.12938/60),
			Longitude:  some(-(121 + 18.8459/60)),
			Date:       on(9, 6, 24),
			Mode:       sentence.InvalidMode,
			NavStatus:  InvalidNavStatus,
		},
	},
	// Source: testdata/corpus/gpsd/quectel-lc29h.log:108. NMEA 4.10 after a cold start: only the
	// time and date are known.
	"Quectel LC29H [no fix]": {
		input: "$GNRMC,124626.966,V,,,,,,,301126,,,N,V*22",
		expected: RMC{
			Talker:     "GN",
			FixTime:    at(12, 46, 26, 966),
			DataStatus: sentence.InvalidDataStatus,
			Date:       on(30, 11, 26),
			Mode:       sentence.InvalidMode,
			NavStatus:  InvalidNavStatus,
		},
	},
	// Scenario: every field empty (the time and date too), in the NMEA 2.0 form
	"All Empty [NMEA 2.0]": {
		input:    withChecks("GPRMC,,,,,,,,,,,"),
		expected: RMC{Talker: "GP"},
	},
	// Scenario: the NMEA 4.10 form with Mode and NavStatus present but empty
	"Empty Mode and NavStatus [NMEA 4.10]": {
		input: withChecks("GARMC,092725.00,V,,,,,,,020211,,,,"),
		expected: RMC{
			Talker:     "GA",
			FixTime:    at(9, 27, 25, 0),
			DataStatus: sentence.InvalidDataStatus,
			Date:       on(2, 2, 11),
		},
	},
	// Scenario: a zero magnetic variation with a westerly direction ("000.0,W"), as in the second
	// example of issue #20
	"Zero Westerly Variation": {
		input: withChecks("GPRMC,111357.771,A,5231.364,N,01324.240,E,10.903,221.5,020620,000.0,W"),
		expected: RMC{
			Talker:            "GP",
			FixTime:           at(11, 13, 57, 771),
			DataStatus:        sentence.ValidDataStatus,
			Latitude:          some(52 + 31.364/60),
			Longitude:         some(13 + 24.240/60),
			SpeedKnots:        some(10.903),
			Course:            some(221.5),
			Date:              on(2, 6, 20),
			MagneticVariation: some(0),
		},
	},
	// Scenario: a lower-case sentence with a lower-case checksum ("4e")
	"Lower Case": {
		input: strings.ToLower(withChecks("gnrmc,091232.000,a,4813.0535,n,00824.8697,e,0.00,0.00,101015,015.5,w,d,c")),
		expected: RMC{
			Talker:            "GN",
			FixTime:           at(9, 12, 32, 0),
			DataStatus:        sentence.ValidDataStatus,
			Latitude:          some(48 + 13.0535/60),
			Longitude:         some(8 + 24.8697/60),
			SpeedKnots:        some(0),
			Course:            some(0),
			Date:              on(10, 10, 15),
			MagneticVariation: some(-15.5),
			Mode:              sentence.DifferentialMode,
			NavStatus:         CautionNavStatus,
		},
	},
	// Scenario: every range at its lower bound (in NMEA 2.0 form), with literal zeros
	"Range Bounds [lower]": {
		input: withChecks("GPRMC,000000,A,9000.000,S,18000.000,W,0,0,010100,180,W"),
		expected: RMC{
			Talker:            "GP",
			FixTime:           at(0, 0, 0, 0),
			DataStatus:        sentence.ValidDataStatus,
			Latitude:          some(-90),
			Longitude:         some(-180),
			SpeedKnots:        some(0),
			Course:            some(0),
			Date:              on(1, 1, 0),
			MagneticVariation: some(-180),
		},
	},
	// Scenario: every range at its upper bound (a course of 360.0, as Garmin receivers send), a
	// leap second, and the newer Mode and NavStatus letters
	"Range Bounds [upper]": {
		input: withChecks("BDRMC,235960.999,A,9000.000,N,18000.000,E,999.9,360.0,311299,180.0,E,P,S"),
		expected: RMC{
			Talker:            "BD",
			FixTime:           at(23, 59, 60, 999),
			DataStatus:        sentence.ValidDataStatus,
			Latitude:          some(90),
			Longitude:         some(180),
			SpeedKnots:        some(999.9),
			Course:            some(360),
			Date:              on(31, 12, 99),
			MagneticVariation: some(180),
			Mode:              sentence.PreciseMode,
			NavStatus:         SafeNavStatus,
		},
	},
	// Scenario: fields after element [13] are ignored
	"Extra Trailing Fields": {
		input: withChecks("GLRMC,161229.487,A,3723.2475,N,12158.3416,W,0.13,309.62,290204,015.5,E,R,U,EXTRA,1"),
		expected: RMC{
			Talker:            "GL",
			FixTime:           at(16, 12, 29, 487),
			DataStatus:        sentence.ValidDataStatus,
			Latitude:          some(37 + 23.2475/60),
			Longitude:         some(-(121 + 58.3416/60)),
			SpeedKnots:        some(0.13),
			Course:            some(309.62),
			Date:              on(29, 2, 4),
			MagneticVariation: some(15.5),
			Mode:              sentence.RTKMode,
			NavStatus:         UnsafeNavStatus,
		},
	},
	// Source: testdata/corpus/gpsd/cat-ms352.log:8. "999.9000,E" means the magnetic variation is
	// not available, so it is absent.
	"Caterpillar MS352 [variation not available]": {
		input: "$GPRMC,113938.50,A,3842.86006889,N,11705.43645510,W,0.011,46.405,231122,999.9000,E,D*2E",
		expected: RMC{
			Talker:     "GP",
			FixTime:    at(11, 39, 38, 500),
			DataStatus: sentence.ValidDataStatus,
			Latitude:   some(38 + 42.86006889/60),
			Longitude:  some(-(117 + 5.43645510/60)),
			SpeedKnots: some(0.011),
			Course:     some(46.405),
			Date:       on(23, 11, 22),
			Mode:       sentence.DifferentialMode,
		},
	},
	// Source: testdata/corpus/gpsd/myguide-3100.log:107. A direction without a magnetic variation
	// (",,W"): the variation is absent.
	"Typhoon MyGuide 3100 [direction without variation]": {
		input: "$GPRMC,105036.80,A,5612.9956,N,00306.7155,W,0.198,246.533,081009,,W,A*17",
		expected: RMC{
			Talker:     "GP",
			FixTime:    at(10, 50, 36, 800),
			DataStatus: sentence.ValidDataStatus,
			Latitude:   some(56 + 12.9956/60),
			Longitude:  some(-(3 + 6.7155/60)),
			SpeedKnots: some(0.198),
			Course:     some(246.533),
			Date:       on(8, 10, 9),
			Mode:       sentence.AutonomousMode,
		},
	},
	// Source: testdata/corpus/gpsd/saab-r4.log:13. A single, empty magnetic variation element
	// followed by the mode (12 segments).
	"Saab R4 [single variation element]": {
		input: "$GPRMC,130711.00,A,5012.790800,N,00806.879600,W,0.5,3.0,010611,,A*6A",
		expected: RMC{
			Talker:     "GP",
			FixTime:    at(13, 7, 11, 0),
			DataStatus: sentence.ValidDataStatus,
			Latitude:   some(50 + 12.7908/60),
			Longitude:  some(-(8 + 6.8796/60)),
			SpeedKnots: some(0.5),
			Course:     some(3.0),
			Date:       on(1, 6, 11),
			Mode:       sentence.AutonomousMode,
		},
	},
	// Source: testdata/corpus/gpsd/motorola-t805.log:63. A single magnetic variation element ("0",
	// with no direction, so absent) followed by the mode; no course while stationary.
	"Motorola T805 [single variation element]": {
		input: "$GPRMC,212631.000,A,4839.9411,N,00214.9065,E,0.00,,181207,0,A*62",
		expected: RMC{
			Talker:     "GP",
			FixTime:    at(21, 26, 31, 0),
			DataStatus: sentence.ValidDataStatus,
			Latitude:   some(48 + 39.9411/60),
			Longitude:  some(2 + 14.9065/60),
			SpeedKnots: some(0),
			Date:       on(18, 12, 7),
			Mode:       sentence.AutonomousMode,
		},
	},
	// Source: testdata/corpus/gpsd/motorola-t805.log:17. The same form before the first fix: "N" is
	// the mode, not a direction.
	"Motorola T805 [single variation element, no fix]": {
		input: "$GPRMC,212607.891,V,,,,,,,181207,0,N*5C",
		expected: RMC{
			Talker:     "GP",
			FixTime:    at(21, 26, 7, 891),
			DataStatus: sentence.InvalidDataStatus,
			Date:       on(18, 12, 7),
			Mode:       sentence.InvalidMode,
		},
	},
	// Source: testdata/corpus/gpsd/mtk-3301.log:25. The placeholder position of an MTK receiver
	// before its first fix: "8960.000000,N" is 89 degrees 60 minutes, i.e. 90 degrees north.
	"MTK-3301 [placeholder position]": {
		input: "$GPRMC,235946.005,V,8960.000000,N,00000.000000,E,0.000,0.00,050180,,,N*47",
		expected: RMC{
			Talker:     "GP",
			FixTime:    at(23, 59, 46, 5),
			DataStatus: sentence.InvalidDataStatus,
			Latitude:   some(90),
			Longitude:  some(0),
			SpeedKnots: some(0),
			Course:     some(0),
			Date:       on(5, 1, 80),
			Mode:       sentence.InvalidMode,
		},
	},
	// Scenario: 12 segments ending in "E", which is read as a direction (NMEA 2.0), not as the
	// mode EstimatedMode after a single variation element
	"Twelve Segments Ending in E": {
		input: withChecks("GPRMC,161229.487,A,3723.2475,N,12158.3416,W,0.13,309.62,120598,0,E"),
		expected: RMC{
			Talker:            "GP",
			FixTime:           at(16, 12, 29, 487),
			DataStatus:        sentence.ValidDataStatus,
			Latitude:          some(37 + 23.2475/60),
			Longitude:         some(-(121 + 58.3416/60)),
			SpeedKnots:        some(0.13),
			Course:            some(309.62),
			Date:              on(12, 5, 98),
			MagneticVariation: some(0),
		},
	},
	// Scenario: a magnetic variation above 180, which is read as "not available"
	"Variation Above 180": {
		input: withField(10, "180.1"),
		expected: RMC{
			Talker:     "GP",
			FixTime:    at(16, 12, 29, 487),
			DataStatus: sentence.ValidDataStatus,
			Latitude:   some(37 + 23.2475/60),
			Longitude:  some(-(121 + 58.3416/60)),
			SpeedKnots: some(0.13),
			Course:     some(309.62),
			Date:       on(12, 5, 98),
			Mode:       sentence.AutonomousMode,
			NavStatus:  InvalidNavStatus,
		},
	},
}

type badVec struct {
	input   string
	segment int
	errMsg  string // the message without the "sentence segment [n] " prefix
}

var badTestData = map[string]badVec{
	"Wrong Type": {input: withField(0, "GPVTG"), segment: 0,
		errMsg: "must be \"??RMC\" (any talker, case insensitive) but was \"GPVTG\": unexpected sentence type"},
	"Proprietary": {input: withField(0, "PXRMC"), segment: 0,
		errMsg: "must be \"??RMC\" (any talker, case insensitive) but was \"PXRMC\": unexpected sentence type"},
	"Bad FixTime": {input: withField(1, "bad"), segment: 1,
		errMsg: "must be a time in hhmmss.sss format but was \"bad\": integer part must be 5 or 6 digits"},
	"FixTime Out of Range": {input: withField(1, "240000"), segment: 1,
		errMsg: "must be a time in hhmmss.sss format but was \"240000\": hour 24 out of range [0, 23]"},
	"Bad DataStatus": {input: withField(2, "X"), segment: 2,
		errMsg: "must be a DataStatus but was \"X\""},
	"Bad Latitude": {input: withField(3, "bad"), segment: 3,
		errMsg: "must be an angle in ddmm.mmmm format but was \"bad\""},
	"Negative Latitude": {input: withField(3, "-3723.2475"), segment: 3,
		errMsg: "must be an angle in ddmm.mmmm format but was \"-3723.2475\""},
	"Latitude Minutes": {input: withField(3, "3760.500"), segment: 3,
		errMsg: "must have at most 60 minutes but was \"3760.500\""},
	"Latitude Above 90": {input: withField(3, "9000.001"), segment: 3,
		errMsg: "must be at most 90 degrees but was \"9000.001\""},
	"Latitude Without Value": {input: withField(3, ""), segment: 3,
		errMsg: "must not be empty when segment [4] is \"N\""},
	"Latitude Without Hemisphere": {input: withField(4, ""), segment: 4,
		errMsg: "must not be empty when segment [3] is \"3723.2475\""},
	"Bad NorthSouth": {input: withField(4, "E"), segment: 4,
		errMsg: "must be \"N\" or \"S\" but was \"E\""},
	"Bad Longitude": {input: withField(5, "1e4"), segment: 5,
		errMsg: "must be an angle in dddmm.mmmm format but was \"1e4\""},
	"Longitude Minutes": {input: withField(5, "12160.5"), segment: 5,
		errMsg: "must have at most 60 minutes but was \"12160.5\""},
	"Longitude Above 180": {input: withField(5, "18000.001"), segment: 5,
		errMsg: "must be at most 180 degrees but was \"18000.001\""},
	"Longitude Without Value": {input: withField(5, ""), segment: 5,
		errMsg: "must not be empty when segment [6] is \"W\""},
	"Longitude Without Hemisphere": {input: withField(6, ""), segment: 6,
		errMsg: "must not be empty when segment [5] is \"12158.3416\""},
	"Bad EastWest": {input: withField(6, "N"), segment: 6,
		errMsg: "must be \"E\" or \"W\" but was \"N\""},
	"Bad SpeedKnots": {input: withField(7, "bad"), segment: 7,
		errMsg: "must be a decimal number but was \"bad\""},
	"Negative SpeedKnots": {input: withField(7, "-0.1"), segment: 7,
		errMsg: "must be at least 0 but was \"-0.1\""},
	"Bad Course": {input: withField(8, "0x10"), segment: 8,
		errMsg: "must be a decimal number but was \"0x10\""},
	"Negative Course": {input: withField(8, "-0.1"), segment: 8,
		errMsg: "must be within [0, 360] but was \"-0.1\""},
	"Course Above 360": {input: withField(8, "360.01"), segment: 8,
		errMsg: "must be within [0, 360] but was \"360.01\""},
	"Bad Date": {input: withField(9, "12-05-98"), segment: 9,
		errMsg: "must be a date in ddmmyy format but was \"12-05-98\": must be exactly 6 digits"},
	"Date Month Out of Range": {input: withField(9, "121398"), segment: 9,
		errMsg: "must be a date in ddmmyy format but was \"121398\": month 13 out of range [1, 12]"},
	"Date Day Out of Range": {input: withField(9, "310498"), segment: 9,
		errMsg: "must be a date in ddmmyy format but was \"310498\": day 31 out of range [1, 30]"},
	"Date Day Zero": {input: withField(9, "000198"), segment: 9,
		errMsg: "must be a date in ddmmyy format but was \"000198\": day 0 out of range [1, 31]"},
	"Bad MagneticVariation": {input: withField(10, "NaN"), segment: 10,
		errMsg: "must be a decimal number but was \"NaN\""},
	"Signed MagneticVariation": {input: withField(10, "-15.5"), segment: 10,
		errMsg: "must be an unsigned decimal number but was \"-15.5\""},
	"Bad Direction Without Variation": {
		input:   withChecks("GPRMC,161229.487,A,3723.2475,N,12158.3416,W,0.13,309.62,120598,,X,A"),
		segment: 11, errMsg: "must be \"E\" or \"W\" but was \"X\""},
	"Bad Single Variation Element": {
		input:   withChecks("GPRMC,161229.487,A,3723.2475,N,12158.3416,W,0.13,309.62,120598,-1,A"),
		segment: 10, errMsg: "must be at least 0 but was \"-1\""},
	"Twelve Segments, Neither Direction Nor Mode": {
		input:   withChecks("GPRMC,161229.487,A,3723.2475,N,12158.3416,W,0.13,309.62,120598,0,X"),
		segment: 11, errMsg: "must be \"E\" or \"W\" but was \"X\""},
	"MagneticVariation Without Direction": {input: withField(11, ""), segment: 11,
		errMsg: "must not be empty when segment [10] is \"015.5\""},
	"Bad MagneticVariation Direction": {input: withField(11, "N"), segment: 11,
		errMsg: "must be \"E\" or \"W\" but was \"N\""},
	"Bad Mode": {input: withField(12, "X"), segment: 12,
		errMsg: "must be a Mode but was \"X\""},
	"Bad NavStatus": {input: withField(13, "X"), segment: 13,
		errMsg: "must be a NavStatus but was \"X\""},
	"Mode Letter as NavStatus": {input: withField(13, "A"), segment: 13,
		errMsg: "must be a NavStatus but was \"A\""},
	"Too Few Segments [no variation direction]": {input: withChecks("GPRMC,161229.487,A,3723.2475,N,12158.3416,W,0.13,309.62,120598,"),
		segment: 11, errMsg: "is missing (the sentence has 11 segments)"},
	"Too Few Segments [position only]": {input: withChecks("GPRMC,161229.487,A,3723.2475"), segment: 4,
		errMsg: "is missing (the sentence has 4 segments)"},
}

// errorKindData holds sentences that fail before any field is read, or on the sentence type, with
// the sentinel error each must wrap.
var errorKindData = map[string]struct {
	input string
	want  error
}{
	// Source: issue #20. A byte was lost in transit: inserting the missing "." into the speed (e.g.
	// "109.03") restores the declared checksum.
	"Checksum Mismatch [issue #20]": {
		input: "$GPRMC,111357.771,A,5231.364,N,01324.240,E,10903,221.5,020620,000.0,W*44",
		want:  sentence.ErrChecksumMismatch,
	},
	// Source: testdata/corpus/gpsd/gp-320fw-2019-04-07-coldboot.log:27, truncated mid-sentence.
	"Checksum Mismatch [GPS-320FW]": {
		input: "$GPRMC,000344.03,A,4808.9992,N,4,02.3*05",
		want:  sentence.ErrChecksumMismatch,
	},
	// Source: testdata/corpus/gpsd/gp-320fw-2019-04-07-coldboot.log:36, cut short and padded with
	// NUL bytes and spaces.
	"Truncated [GPS-320FW]": {
		input: "$GPRMC,000346.03,A,4808" + strings.Repeat("\x00", 12) + strings.Repeat(" ", 18) + "\r\n",
		want:  sentence.ErrMalformedSentence,
	},
	"Missing Start Delimiter": {
		input: "GPRMC,142216,A,3348.452,N,11821.143,W,000.0,353.6,081002,013.8,E*66",
		want:  sentence.ErrMalformedSentence,
	},
	"Missing Checksum": {
		input: "$GPRMC,142216,A,3348.452,N,11821.143,W,000.0,353.6,081002,013.8,E",
		want:  sentence.ErrMalformedSentence,
	},
	"Junk After Checksum": {
		input: "$GPRMC,142216,A,3348.452,N,11821.143,W,000.0,353.6,081002,013.8,E*66 ",
		want:  sentence.ErrMalformedSentence,
	},
	"Unexpected Type": {
		input: "$GPGLL,3723.2475,N,12158.3416,W,161229.487,A,A*41",
		want:  sentence.ErrUnexpectedType,
	},
}

// assertRMC fails t unless got equals want, comparing coordinates to within
// nmeatest.CoordinateTolerance.
func assertRMC(t *testing.T, want, got RMC) {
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
			if err := sentence.VerifyChecksum(vec.input); err != nil {
				t.Fatalf("test vector has an invalid checksum: %v", err)
			}

			actual, err := Parse(vec.input)
			if err != nil {
				t.Fatalf("parsing failed: %v", err)
			}

			assertRMC(t, vec.expected, *actual)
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
	for title, tt := range errorKindData {
		t.Run(title, func(t *testing.T) {
			result, err := Parse(tt.input)
			if result != nil {
				t.Errorf("result should have been nil but was %+v", result)
			}

			if !errors.Is(err, tt.want) {
				t.Errorf("errors.Is(%v, %v) should have been true", err, tt.want)
			}

			if _, ok := nmeatest.Classify(err); !ok {
				t.Errorf("error %q breaks the error contract", err)
			}
		})
	}
}

// lineTerminators are the line endings that Parse ignores after the checksum.
var lineTerminators = []string{"\r\n", "\n"}

func TestParse_lineTerminators(t *testing.T) {
	for _, term := range lineTerminators {
		t.Run(fmt.Sprintf("%q", term), func(t *testing.T) {
			if _, err := Parse(goodTestData["NaviLock NL-8002U [NMEA 4.10]"].input + term); err != nil {
				t.Errorf("parsing a sentence ending in %q failed: %v", term, err)
			}
		})
	}
}

// firstErrorData holds sentences with several bad segments, with the segment whose error Parse
// must report.
var firstErrorData = map[string]struct {
	input   string
	segment int
}{
	"Status Then Everything": {input: withChecks("GPRMC,161229.487,X,bad,X,bad,X,-1,400,bad,bad,X,X,X"), segment: 2},
	"Hemisphere Then Speed":  {input: withChecks("GPRMC,161229.487,A,3723.2475,X,12158.3416,W,bad,309.62,120598,,"), segment: 4},
	"Date Then Variation":    {input: withChecks("GPRMC,161229.487,A,,,,,0.13,309.62,999999,-1,X,X,X"), segment: 9},
	"Variation Then Mode":    {input: withChecks("GPRMC,161229.487,A,,,,,,,120598,015.5,X,X,X"), segment: 11},
	"Mode Then NavStatus":    {input: withChecks("GPRMC,161229.487,A,,,,,,,120598,,,X,X"), segment: 12},
}

func TestParse_firstErrorWins(t *testing.T) {
	for title, tt := range firstErrorData {
		t.Run(title, func(t *testing.T) {
			_, err := Parse(tt.input)

			var pe *sentence.ParsingError
			if !errors.As(err, &pe) || pe.Segment != tt.segment {
				t.Errorf("expected the error for segment [%d] but got %v", tt.segment, err)
			}
		})
	}
}

// dateTimeData holds sentences with the instant that Date.V.Time(FixTime.V) must give for them.
var dateTimeData = map[string]struct {
	input string
	want  time.Time
}{
	"SiRF [1998]": {
		input: goodTestData["SiRF [NMEA 2.0]"].input,
		want:  time.Date(1998, time.May, 12, 16, 12, 29, 487*int(time.Millisecond), time.UTC),
	},
	"Quectel LC29H [2026]": {
		input: goodTestData["Quectel LC29H [no fix]"].input,
		want:  time.Date(2026, time.November, 30, 12, 46, 26, 966*int(time.Millisecond), time.UTC),
	},
	// Source: testdata/corpus/gpsd/gp-320fw-2019-04-07-coldboot.log:148, whose header explains
	// that 220899 is the GPS week 0 date 1999-08-22.
	"GPS-320FW [week 0]": {
		input: "$GPRMC,000435.00,V,0000.0000,N,00000.0000,E,,,220899,,,N*4C",
		want:  time.Date(1999, time.August, 22, 0, 4, 35, 0, time.UTC),
	},
}

func TestParse_dateTime(t *testing.T) {
	for title, tt := range dateTimeData {
		t.Run(title, func(t *testing.T) {
			r, err := Parse(tt.input)
			if err != nil {
				t.Fatalf("parsing failed: %v", err)
			}

			if !r.Date.Valid || !r.FixTime.Valid {
				t.Fatalf("Date %+v and FixTime %+v should both be present", r.Date, r.FixTime)
			}

			if got := r.Date.V.Time(r.FixTime.V); !got.Equal(tt.want) {
				t.Errorf("Date.Time(FixTime) should be %v but was %v", tt.want, got)
			}
		})
	}
}

func TestRMC_NMEASentence(t *testing.T) {
	var s sentence.NMEASentence = RMC{Talker: "GN"}
	if s.TalkerID() != "GN" || s.SentenceType() != "RMC" {
		t.Errorf("unexpected TalkerID %q or SentenceType %q", s.TalkerID(), s.SentenceType())
	}
}

// checkInvariants fails t if r breaks a guarantee documented on RMC.
func checkInvariants(t *testing.T, r *RMC) {
	t.Helper()

	if !nmeatest.IsTalker(r.Talker) {
		t.Errorf("invalid Talker %q", r.Talker)
	}

	nmeatest.CheckTime(t, "FixTime", r.FixTime)
	nmeatest.CheckRange(t, "Latitude", r.Latitude, -90, 90)
	nmeatest.CheckRange(t, "Longitude", r.Longitude, -180, 180)
	nmeatest.CheckRange(t, "SpeedKnots", r.SpeedKnots, 0, math.Inf(1))
	nmeatest.CheckRange(t, "Course", r.Course, 0, 360)
	nmeatest.CheckDate(t, "Date", r.Date)
	nmeatest.CheckRange(t, "MagneticVariation", r.MagneticVariation, -180, 180)

	nmeatest.CheckEnum(t, "DataStatus", r.DataStatus)

	nmeatest.CheckEnum(t, "Mode", r.Mode)

	nmeatest.CheckEnum(t, "NavStatus", r.NavStatus)
}

// addSeeds adds every sentence that the tests in this file parse to the seed corpus of f
// (ExampleParse's sentences are in goodTestData).
func addSeeds(f *testing.F) {
	f.Helper()

	for _, vec := range goodTestData {
		f.Add(vec.input)

		for _, term := range lineTerminators {
			f.Add(vec.input + term)
		}
	}

	for _, vec := range badTestData {
		f.Add(vec.input)
	}

	for _, vec := range errorKindData {
		f.Add(vec.input)
	}

	for _, vec := range firstErrorData {
		f.Add(vec.input)
	}

	for _, vec := range dateTimeData {
		f.Add(vec.input)
	}
}

func FuzzParse(f *testing.F) {
	addSeeds(f)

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
		"$GNRMC,091503.000,A,4813.0509,N,00824.8699,E,6.56,175.87,101015,,,A,V*0B", // NMEA 4.10
		"$GPRMC,161229.487,A,3723.2475,N,12158.3416,W,0.13,309.62,120598,,*10",     // NMEA 2.0
	} {
		rmc, err := Parse(s)
		if err != nil {
			fmt.Println(err)

			continue
		}

		fmt.Printf("%s: status %v, %.6f, %.6f, %v kn, course %v, mode %q\n",
			rmc.Talker, rmc.DataStatus, rmc.Latitude.V, rmc.Longitude.V, rmc.SpeedKnots, rmc.Course, rmc.Mode)

		if rmc.Date.Valid && rmc.FixTime.Valid {
			fmt.Println("  fixed at", rmc.Date.V.Time(rmc.FixTime.V).Format(time.RFC3339Nano))
		}
	}
	// Output:
	// GN: status A, 48.217515, 8.414498, 6.56 kn, course 175.87, mode "A"
	//   fixed at 2015-10-10T09:15:03Z
	// GP: status A, 37.387458, -121.972360, 0.13 kn, course 309.62, mode ""
	//   fixed at 1998-05-12T16:12:29.487Z
}

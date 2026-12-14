package nmea_test

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/mab-go/nmea"
	"github.com/mab-go/nmea/internal/nmeatest"
	"github.com/mab-go/nmea/sentence"
	"github.com/mab-go/nmea/sentence/gga"
	"github.com/mab-go/nmea/sentence/gll"
	"github.com/mab-go/nmea/sentence/gsa"
	"github.com/mab-go/nmea/sentence/gsv"
	"github.com/mab-go/nmea/sentence/rmc"
	"github.com/mab-go/nmea/sentence/vtg"
)

// direct parses s with the Parse function of the package for sentenceType.
//
//nolint:ireturn // It returns whichever sentence type the package parses.
func direct(sentenceType, s string) (sentence.NMEASentence, error) {
	switch sentenceType {
	case "GGA":
		return gga.Parse(s)
	case "GLL":
		return gll.Parse(s)
	case "GSA":
		return gsa.Parse(s)
	case "GSV":
		return gsv.Parse(s)
	case "RMC":
		return rmc.Parse(s)
	case "VTG":
		return vtg.Parse(s)
	}

	return nil, fmt.Errorf("no package for %q", sentenceType)
}

var dispatchTestData = []struct {
	input        string
	talker, kind string
}{
	{input: "$GPGGA,174800.864,4002.741,N,07618.550,W,1,12,1.0,0.0,M,0.0,M,,*70", talker: "GP", kind: "GGA"},
	{input: nmeatest.WithChecksum("GNGGA,123519,4807.038,N,01131.000,E,1,08,0.9,545.4,M,46.9,M,,"), talker: "GN",
		kind: "GGA"},
	{input: nmeatest.WithChecksum("gngga,123519,4807.038,n,01131.000,e,1,08,0.9,545.4,m,46.9,m,,"), talker: "GN",
		kind: "GGA"},
	{input: "$GPGLL,3723.2475,N,12158.3416,W,161229.487,A,A*41", talker: "GP", kind: "GLL"},
	{input: nmeatest.WithChecksum("GNGLL,4717.11364,N,00833.91565,E,092321.00,A,A"), talker: "GN", kind: "GLL"},
	{input: "$GPGSA,A,3,03,22,06,19,11,14,32,01,28,18,,,1.8,0.8,1.6*3F", talker: "GP", kind: "GSA"},
	{input: nmeatest.WithChecksum("GNGSA,A,3,80,71,73,79,69,,,,,,,,1.83,1.09,1.47,2"), talker: "GN", kind: "GSA"},
	{input: nmeatest.WithChecksum("GLGSA,A,3,80,71,73,79,69,,,,,,,,1.83,1.09,1.47"), talker: "GL", kind: "GSA"},
	{input: nmeatest.WithChecksum("GAGSA,A,3,07,08,,,,,,,,,,,1.83,1.09,1.47,3") + "\r\n", talker: "GA", kind: "GSA"},
	{input: nmeatest.WithChecksum("GBGSA,A,3,201,202,,,,,,,,,,,1.83,1.09,1.47,4"), talker: "GB", kind: "GSA"},
	{input: "$GPRMC,161229.487,A,3723.2475,N,12158.3416,W,0.13,309.62,120598,,*10", talker: "GP", kind: "RMC"},
	{input: "$GNRMC,091232.000,A,4813.0535,N,00824.8697,E,0.00,0.00,101015,,,A,V*06", talker: "GN", kind: "RMC"},
	{input: "$GPVTG,054.7,T,034.4,M,005.5,N,010.2,K*48", talker: "GP", kind: "VTG"},
	{input: "$GNVTG,,T,,M,0.025,N,0.045,K,A*3B", talker: "GN", kind: "VTG"},
	{input: "$GPGSV,1,1,00*79", talker: "GP", kind: "GSV"},
	{input: nmeatest.WithChecksum("GNGSV,1,1,02,01,40,083,46,193,55,154,42"), talker: "GN", kind: "GSV"},
	{input: nmeatest.WithChecksum("GLGSV,3,3,11,86,68,359,45,87,30,276,45,94,68,359,,0"), talker: "GL", kind: "GSV"},
	{input: "$GBGSV,1,1,04,09,22,048,13,20,15,298,09,25,43,063,08,32,69,319,11,B*02", talker: "GB", kind: "GSV"},
	{input: nmeatest.WithChecksum("GAGSV,2,1,07,02,14,090,25,07,48,166,38,08,47,060,36,13,11,330,,7"), talker: "GA",
		kind: "GSV"},
}

func TestParse_dispatch(t *testing.T) {
	for _, tt := range dispatchTestData {
		t.Run(tt.input, func(t *testing.T) {
			actual, err := nmea.Parse(tt.input)
			if err != nil {
				t.Fatalf("parsing failed: %v", err)
			}

			if actual.TalkerID() != tt.talker || actual.SentenceType() != tt.kind {
				t.Errorf("expected a %s%s sentence but got %s%s", tt.talker, tt.kind, actual.TalkerID(), actual.SentenceType())
			}

			expected, err := direct(tt.kind, tt.input)
			if err != nil || !reflect.DeepEqual(actual, expected) {
				t.Errorf("nmea.Parse returned %+v but the %s package returned %+v, %v", actual, tt.kind, expected, err)
			}
		})
	}
}

func TestParse_unsupported(t *testing.T) {
	tests := map[string]string{
		nmeatest.WithChecksum("GPTXT,01,01,02,ANTSTATUS=OK"):              "\"GPTXT\"",
		nmeatest.WithChecksum("GPZDA,201530.00,04,07,2002,00,00"):         "\"GPZDA\"",
		nmeatest.WithChecksum("PUBX,00,081350.00,4717.113210,N"):          "\"PUBX\"",
		nmeatest.WithChecksum("PGRME,15.0,M,45.0,M,25.0,M"):               "\"PGRME\"",
		nmeatest.WithChecksum("PXGGA,123519,4807.038,N,01131.000,E,1,08"): "\"PXGGA\"",
		nmeatest.WithChecksum("GPGGAX,123519"):                            "\"GPGGAX\"",
		nmeatest.WithChecksum("G1GGA,123519"):                             "\"G1GGA\"",
		"!AIVDM,1,1,,A,13aEOK?P00PD2wVMdLDRhgvL289?,0*26":                 "\"!AIVDM\"",
		"!" + nmeatest.WithChecksum("GPGGA,123519")[1:]:                   "\"!GPGGA\"",
	}
	for input, address := range tests {
		t.Run(input, func(t *testing.T) {
			actual, err := nmea.Parse(input)
			if actual != nil {
				t.Errorf("result should have been nil but was %+v", actual)
			}

			if !errors.Is(err, sentence.ErrUnsupportedType) {
				t.Fatalf("expected ErrUnsupportedType but got %v", err)
			}

			if expected := "unsupported sentence type: " + address; err.Error() != expected {
				t.Errorf("expected error %q but got %q", expected, err.Error())
			}
		})
	}
}

func TestParse_errors(t *testing.T) {
	tests := map[string]struct {
		input    string
		category nmeatest.Category
	}{
		"Malformed":         {input: "GPGGA,123519*00", category: nmeatest.Malformed},
		"Empty Body":        {input: nmeatest.WithChecksum(""), category: nmeatest.Malformed},
		"Empty Address":     {input: nmeatest.WithChecksum(",123519"), category: nmeatest.Malformed},
		"Empty":             {input: "", category: nmeatest.Malformed},
		"Spliced Sentences": {input: "$GPGGA,1235$GPGLL,4916.45*0C", category: nmeatest.Malformed},
		"Checksum Mismatch": {input: "$GPGLL,3723.2475,N,12158.3416,W,161229.487,A,A*FE", category: nmeatest.Checksum},
		"Bad Field":         {input: nmeatest.WithChecksum("GPGSA,X,3,03,,,,,,,,,,,,1.8,0.8,1.6"), category: nmeatest.Field},
		// A proprietary or unknown sentence with a bad checksum is a checksum error, not unsupported.
		"Unsupported With Bad Checksum": {input: "$PGRME,15.0,M,45.0,M,25.0,M*00", category: nmeatest.Checksum},
	}
	for title, tt := range tests {
		t.Run(title, func(t *testing.T) {
			actual, err := nmea.Parse(tt.input)
			if actual != nil { // an interface holding a typed nil pointer would fail this check
				t.Errorf("result should have been nil but was %#v", actual)
			}

			if category, ok := nmeatest.Classify(err); !ok || category != tt.category {
				t.Errorf("expected an error in category %q but got %q (ok=%v): %v", tt.category, category, ok, err)
			}
		})
	}
}

func FuzzParse(f *testing.F) {
	for _, tt := range dispatchTestData {
		f.Add(tt.input)
	}

	f.Add("$GPTXT,01,01,02,ANTSTATUS=OK*3B")
	f.Add("$GPGLL,3723.2475,N,12158.3416,W,161229.487,A,A*FE")

	f.Fuzz(func(t *testing.T, s string) {
		result, err := nmea.Parse(s)
		if err != nil {
			if result != nil {
				t.Fatalf("result should be nil on error but was %#v", result)
			}

			if _, ok := nmeatest.Classify(err); !ok {
				t.Fatalf("error %q breaks the error contract", err)
			}

			return
		}

		if !nmeatest.IsTalker(result.TalkerID()) {
			t.Errorf("invalid TalkerID %q", result.TalkerID())
		}

		expected, err := direct(result.SentenceType(), s)
		if err != nil || !reflect.DeepEqual(result, expected) {
			t.Errorf("nmea.Parse returned %+v but the %s package returned %+v, %v",
				result, result.SentenceType(), expected, err)
		}
	})
}

func ExampleParse() {
	lines := []string{
		"$GNRMC,091232.000,A,4813.0535,N,00824.8697,E,0.00,0.00,101015,,,A,V*06",
		"$GNGGA,092725.00,4717.11399,N,00833.91590,E,1,08,1.01,499.6,M,48.0,M,,*45",
		"$GBGSV,1,1,04,09,22,048,13,20,15,298,09,25,43,063,08,32,69,319,11,B*02",
		"$GPTXT,01,01,02,ANTSTATUS=OK*3B",
		"$GNGLL,4717.11364,N,00833.91565,E,092321.00,A,A*00",
	}

	for _, line := range lines {
		s, err := nmea.Parse(line) // a trailing "\r\n" is fine

		switch v := s.(type) {
		case *rmc.RMC:
			when := v.Date.V.Time(v.FixTime.V)
			fmt.Printf("%s RMC: %.6f, %.6f at %s, %v knots\n", v.Talker, v.Latitude.V, v.Longitude.V,
				when.Format(time.RFC3339), v.SpeedKnots)
		case *gga.GGA:
			fmt.Printf("%s GGA: fix quality %v, %v satellites, altitude %v m\n", v.Talker, v.FixQuality, v.SatCount,
				v.Altitude)
		case *gsv.GSV:
			fmt.Printf("%s GSV: %d of %d satellites in view, signal ID %v\n", v.Talker, len(v.Satellites),
				v.SatellitesInView, v.SignalID)
		default:
			switch {
			case errors.Is(err, sentence.ErrUnsupportedType):
				fmt.Println("skipped:", err)
			case err != nil:
				fmt.Println("rejected:", err)
			}
		}
	}
	// Output:
	// GN RMC: 48.217558, 8.414495 at 2015-10-10T09:12:32Z, 0 knots
	// GN GGA: fix quality 1, 8 satellites, altitude 499.6 m
	// GB GSV: 4 of 4 satellites in view, signal ID 11
	// skipped: unsupported sentence type: "GPTXT"
	// rejected: checksum mismatch: calculated checksum value "7E" does not match sentence-specified value of "00"
}

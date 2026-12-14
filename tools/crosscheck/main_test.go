package main

import (
	"reflect"
	"testing"

	"github.com/mab-go/nmea/sentence"
)

// compareLineData are the cases of TestCompareLine.
var compareLineData = []struct {
	name, input, sentenceType string
	diffs                     []diff
	explanation               string // the rule expected to explain every diff
}{
	{name: "GGA agrees", input: "$GPGGA,174800.864,4002.741,N,07618.550,W,1,12,1.0,0.0,M,0.0,M,,*70",
		sentenceType: "GGA"},
	{name: "GGA with DGPS fields agrees",
		input:        "$GPGGA,183730,3907.356,N,12102.482,W,1,05,1.6,646.4,M,-24.1,M,300,123*76",
		sentenceType: "GGA"},
	{name: "GLL agrees", input: "$GPGLL,3723.2475,N,12158.3416,W,161229.487,A,A*41", sentenceType: "GLL"},
	{name: "GLL no fix agrees", input: "$GPGLL,,,,,,V,N*64", sentenceType: "GLL"},
	{name: "GSA agrees", input: "$GPGSA,A,3,03,22,06,19,11,14,32,01,28,18,,,1.8,0.8,1.6*3F", sentenceType: "GSA"},
	{name: "RMC agrees", input: "$GNRMC,091232.000,A,4813.0535,N,00824.8697,E,0.00,0.00,101015,,,A,V*06",
		sentenceType: "RMC"},
	{name: "RMC with variation agrees",
		input:        "$GPRMC,000345.03,A,4808.9993,N,01135.0798,E,000.1,000.0,070419,003.0,E,A*33",
		sentenceType: "RMC"},
	{name: "VTG agrees", input: "$GPVTG,309.62,T,309.65,M,0.000,N,0.000,K,D*21", sentenceType: "VTG"},
	{name: "GSV with an empty block agrees",
		input:        "$GBGSV,4,4,14,44,59,199,40,46,03,052,,1*7C",
		sentenceType: "GSV"},
	{name: "GSV with a hexadecimal signal ID agrees",
		input:        "$GBGSV,1,1,04,09,22,048,13,20,15,298,09,25,43,063,08,32,69,319,11,B*02",
		sentenceType: "GSV"},
	{
		name:         "partial GSV block is KD2",
		input:        "$GPGSV,3,3,12,2,40,16,00,090,*72",
		sentenceType: "GSV",
		diffs: []diff{{field: "(parse)", mine: "error: sentence segment [8] must start a satellite block of 4 " +
			"segments, but only 2 segments remain", theirs: "ok"}},
		explanation: "KD2",
	},
	{
		name:         "magnetic variation 999.9 is KD3",
		input:        "$GPRMC,113938.50,A,3842.86006889,N,11705.43645510,W,0.011,46.405,231122,999.9000,E,D*2E",
		sentenceType: "RMC",
		diffs:        []diff{{field: "MagneticVariation", mine: "absent", theirs: "999.9"}},
		explanation:  "KD3",
	},
	{
		name:         "GSA with 24 PRN slots is KD4",
		input:        "$GPGSA,A,3,23,13,07,25,,,,,,,,,,,,,,,,,,,,,09.2,07.2,05.7*0D",
		sentenceType: "GSA",
		diffs: []diff{{field: "PDOP", mine: "9.2", theirs: "0"}, {field: "HDOP", mine: "7.2", theirs: "0"},
			{field: "VDOP", mine: "5.7", theirs: "0"}},
		explanation: "KD4",
	},
	{
		name:         "GSA with 24 PRN slots and 15 satellites is KD4",
		input:        "$GPGSA,A,3,01,02,03,04,05,06,07,08,09,10,11,12,13,14,15,,,,,,,,,,1.0,2.0,3.0*32",
		sentenceType: "GSA",
		diffs: []diff{{field: "PRNs", mine: `"1 2 3 4 5 6 7 8 9 10 11 12 13 14 15"`,
			theirs: `"1 2 3 4 5 6 7 8 9 10 11 12"`}, {field: "PDOP", mine: "1", theirs: "13"},
			{field: "HDOP", mine: "2", theirs: "14"}, {field: "VDOP", mine: "3", theirs: "15"}},
		explanation: "KD4",
	},
	{
		name:         "RMC with a single magnetic variation element is KD5",
		input:        "$GPRMC,130711.00,A,5012.790800,N,00806.879600,W,0.5,3.0,010611,,A*6A",
		sentenceType: "RMC",
		diffs:        []diff{{field: "(parse)", mine: "ok", theirs: "error: nmea: GPRMC invalid direction: A"}},
		explanation:  "KD5",
	},
	{
		name:         "GGA without element 14 is KD6",
		input:        "$GPGGA,130711,5012.790800,N,00806.879600,W,2,,,,,,,*6A",
		sentenceType: "GGA",
		diffs: []diff{{field: "(parse)", mine: "ok",
			theirs: "error: nmea: GPGGA invalid dgps id: index out of range"}},
		explanation: "KD6",
	},
	{
		name:         "GSA with a decimal element 18 is KD7",
		input:        "$GPGSA,A,3,25,32,,,,,,,,,,,5.1,1.3,4.9,3.3*3D",
		sentenceType: "GSA",
		diffs:        []diff{{field: "(parse)", mine: "ok", theirs: "error: nmea: GPGSA invalid system ID: 3.3"}},
		explanation:  "KD7",
	},
	{
		name:         "GSV block without an ID is KD8",
		input:        "$GLGSV,2,2,08,81,11,130,17,68,38,195,16,70,10,331,,,56,279,,1*7A",
		sentenceType: "GSV",
		diffs: []diff{{field: "Satellites", mine: `"81/11/130/17 68/38/195/16 70/10/331/0"`,
			theirs: `"81/11/130/17 68/38/195/16 70/10/331/0 0/56/279/0"`}},
		explanation: "KD8",
	},
	{name: "unsupported type is skipped", input: "$GPTXT,01,01,02,ANTSTATUS=OK*3B"},
	{name: "both fail is skipped", input: "$GPGGA,garbage*00"},
	{
		name:         "fix quality 8 is KD1",
		input:        "$GPGGA,174800.864,4002.741,N,07618.550,W,8,12,1.0,0.0,M,0.0,M,,*79",
		sentenceType: "GGA",
		diffs:        []diff{{field: "(parse)", mine: "ok", theirs: "error: nmea: GPGGA invalid fix quality: 8"}},
		explanation:  "KD1",
	},
	{
		name:         "over 60 minutes is an unexplained difference",
		input:        "$GPGGA,123519,4860.500,N,01131.000,E,1,08,0.9,545.4,M,46.9,M,,*48",
		sentenceType: "GGA",
		diffs: []diff{{field: "(parse)", mine: "error: sentence segment [2] must have at most 60 minutes " +
			"but was \"4860.500\"", theirs: "ok"}},
	},
}

func TestCompareLine(t *testing.T) {
	for _, tt := range compareLineData {
		t.Run(tt.name, func(t *testing.T) {
			sentenceType, diffs := compareLine(tt.input)
			if sentenceType != tt.sentenceType || !reflect.DeepEqual(diffs, tt.diffs) {
				t.Fatalf("got %q, %+v; want %q, %+v", sentenceType, diffs, tt.sentenceType, tt.diffs)
			}

			for _, d := range diffs {
				if id := explain(sentenceType, tt.input, d); id != tt.explanation {
					t.Errorf("explain(%+v) = %q, want %q", d, id, tt.explanation)
				}
			}
		})
	}
}

func TestComparison(t *testing.T) {
	some := func(v float64) sentence.Optional[float64] { return sentence.Optional[float64]{V: v, Valid: true} }
	someInt := func(v int) sentence.Optional[int] { return sentence.Optional[int]{V: v, Valid: true} }
	tests := []struct {
		name    string
		compare func(c *comparison)
		differs bool
	}{
		{"float equal", func(c *comparison) { c.float("f", some(1.5), 1.5, 0) }, false},
		{"float within tolerance", func(c *comparison) { c.float("f", some(1.5), 1.5+1e-8, 1e-7) }, false},
		{"float differs", func(c *comparison) { c.float("f", some(1.5), 1.6, 1e-7) }, true},
		{"float absent matches 0", func(c *comparison) { c.float("f", sentence.Optional[float64]{}, 0, 0) }, false},
		{"float absent vs value", func(c *comparison) { c.float("f", sentence.Optional[float64]{}, 2, 0) }, true},
		{"float present 0 matches 0", func(c *comparison) { c.float("f", some(0), 0, 0) }, false},
		{"int equal", func(c *comparison) { c.int("i", someInt(3), 3) }, false},
		{"int differs", func(c *comparison) { c.int("i", someInt(3), 4) }, true},
		{"int absent vs value", func(c *comparison) { c.int("i", sentence.Optional[int]{}, 4) }, true},
		{"floatText equal", func(c *comparison) { c.floatText("f", some(1.5), "1.50") }, false},
		{"floatText absent", func(c *comparison) { c.floatText("f", sentence.Optional[float64]{}, "") }, false},
		{"floatText differs", func(c *comparison) { c.floatText("f", some(1.5), "2") }, true},
		{"floatText presence", func(c *comparison) { c.floatText("f", sentence.Optional[float64]{}, "0") }, true},
		{"intText equal", func(c *comparison) { c.intText("i", someInt(42), "0042") }, false},
		{"intText differs", func(c *comparison) { c.intText("i", someInt(42), "x") }, true},
		{"text differs", func(c *comparison) { c.text("s", "A", "V") }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &comparison{}
			tt.compare(c)

			if differs := len(c.diffs) > 0; differs != tt.differs {
				t.Errorf("expected a difference: %v, got %+v", tt.differs, c.diffs)
			}
		})
	}
}

func TestRun(t *testing.T) {
	lines := []line{
		{pos: "a:1", text: "$GPGGA,174800.864,4002.741,N,07618.550,W,8,12,1.0,0.0,M,0.0,M,,*79"},
		{pos: "a:2", text: "$GPGLL,3723.2475,N,12158.3416,W,161229.487,A,A*41"},
		{pos: "a:3", text: "$GPGSA,A,3,03,22,06,19,11,14,32,01,28,18,,,1.8,0.8,1.6*3F"},
		{pos: "a:4", text: "$GNRMC,091232.000,A,4813.0535,N,00824.8697,E,0.00,0.00,101015,,,A,V*06"},
		{pos: "a:5", text: "$GPVTG,309.62,T,309.65,M,0.000,N,0.000,K,D*21"},
		{pos: "a:6", text: "$GPGSV,3,3,12,2,40,16,00,090,*72"},
		{pos: "a:7", text: "$GPGGA,123519,4860.500,N,01131.000,E,1,08,0.9,545.4,M,46.9,M,,*48"},
	}
	if n := run(lines[:6], true); n != 0 {
		t.Errorf("expected no unexplained differences but got %d", n)
	}

	if n := run(lines, false); n != 1 {
		t.Errorf("expected 1 unexplained difference but got %d", n)
	}

	if n := run(lines[:1], false); n != len(comparers)-1 { // only GGA lines compared
		t.Errorf("expected %d unexplained differences for the missing types but got %d", len(comparers)-1, n)
	}
}

func TestExplain_narrow(t *testing.T) {
	tests := map[string]struct {
		sentenceType, input string
		d                   diff
	}{
		"VTG has no rules":          {"VTG", "$GPVTG,,T,,M,,N,,K*4E", diff{field: "(parse)", mine: "ok", theirs: "error"}},
		"GGA error of another kind": {"GGA", "$GPGGA,1,,,,,2,,,,,,,*00", diff{field: "(parse)", mine: "ok", theirs: "error: x"}},
		"GSA DOP with 18 segments":  {"GSA", "$GPGSA,A,3,,,,,,,,,,,,,1,1,1*00", diff{field: "PDOP", mine: "1", theirs: "0"}},
		"GSA DOP with 20 segments": {"GSA", "$GPGSA,A,3,,,,,,,,,,,,,1,1,1,1,9*00",
			diff{field: "VDOP", mine: "1", theirs: "9"}},
		"GSA integer element 18":     {"GSA", "$GPGSA,A,3,,,,,,,,,,,,,1,1,1,3*00", diff{field: "(parse)", mine: "ok", theirs: "invalid system ID: 3"}},
		"GSV other satellites":       {"GSV", "$GPGSV,1,1,01*00", diff{field: "Satellites", mine: `"1/0/0/0"`, theirs: `"2/0/0/0"`}},
		"GSV unquoted satellites":    {"GSV", "$GPGSV,1,1,01*00", diff{field: "Satellites", mine: "1/0/0/0", theirs: "1/0/0/0 0/1/1/1"}},
		"RMC variation within range": {"RMC", "$GPRMC*00", diff{field: "MagneticVariation", mine: "absent", theirs: "15.5"}},
		"RMC direction with 13 segments": {"RMC", "$GPRMC,1,A,,,,,,,,,0,A,A*00",
			diff{field: "(parse)", mine: "ok", theirs: "error: nmea: GPRMC invalid direction: A"}},
		"Unframed line": {"RMC", "GPRMC,1,A,,,,,,,,,0,A*00",
			diff{field: "(parse)", mine: "ok", theirs: "error: nmea: GPRMC invalid direction: A"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if id := explain(tt.sentenceType, tt.input, tt.d); id != "" {
				t.Errorf("explain(%q, %q, %+v) = %q, want \"\"", tt.sentenceType, tt.input, tt.d, id)
			}
		})
	}
}

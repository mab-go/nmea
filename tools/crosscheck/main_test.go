package main

import (
	"reflect"
	"testing"

	"github.com/mab-go/nmea/sentence"
)

func TestCompareLine(t *testing.T) {
	tests := []struct {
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
			name:         "60 minutes is an unexplained difference",
			input:        "$GPGGA,123519,4860.000,N,01131.000,E,1,08,0.9,545.4,M,46.9,M,,*4D",
			sentenceType: "GGA",
			diffs: []diff{{field: "(parse)", mine: "error: sentence segment [2] must have fewer than 60 minutes " +
				"but was \"4860.000\"", theirs: "ok"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sentenceType, diffs := compareLine(tt.input)
			if sentenceType != tt.sentenceType || !reflect.DeepEqual(diffs, tt.diffs) {
				t.Fatalf("got %q, %+v; want %q, %+v", sentenceType, diffs, tt.sentenceType, tt.diffs)
			}

			for _, d := range diffs {
				if id := explain(sentenceType, d); id != tt.explanation {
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
		{pos: "a:4", text: "$GPGGA,123519,4860.000,N,01131.000,E,1,08,0.9,545.4,M,46.9,M,,*4D"},
	}
	if n := run(lines[:3], true); n != 0 {
		t.Errorf("expected no unexplained differences but got %d", n)
	}

	if n := run(lines, false); n != 1 {
		t.Errorf("expected 1 unexplained difference but got %d", n)
	}

	if n := run(lines[:1], false); n != 2 { // no GLL or GSA lines compared
		t.Errorf("expected 2 unexplained differences for the missing types but got %d", n)
	}
}

package gga

import (
	"encoding/json"
	"strconv"
	"testing"
)

func TestFixQuality_text(t *testing.T) {
	for v := InvalidFixQuality; v <= SimulationFixQuality; v++ {
		text := strconv.Itoa(int(v) - 1) // the NMEA text is one less than the value

		var u FixQuality
		if b, err := v.MarshalText(); err != nil || string(b) != text || v.String() != text ||
			u.UnmarshalText([]byte(text)) != nil || u != v {
			t.Errorf("FixQuality %d should round-trip as %q", int(v), text)
		}
	}

	var q FixQuality
	if q.UnmarshalText([]byte("9")) == nil || FixQuality(10).String() != "FixQuality(10)" {
		t.Error("an invalid FixQuality should be rejected")
	}
}

func TestGGA_JSON(t *testing.T) {
	g, err := Parse("$GPGGA,,,,,,,,,,,,,,*56")
	if err != nil {
		t.Fatal(err)
	}

	data, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}

	var back GGA
	if err := json.Unmarshal(data, &back); err != nil || back != *g {
		t.Errorf("%s did not round-trip: got %+v, %v", data, back, err)
	}
}

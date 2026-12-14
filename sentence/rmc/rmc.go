// Package rmc parses RMC (Recommended Minimum Specific GNSS Data) sentences, which report the
// time, date, position, speed, and course of a fix, from any talker (e.g. "$GPRMC" or "$GNRMC").
package rmc // import "github.com/mab-go/nmea/sentence/rmc"

import (
	"math"
	"strings"

	"github.com/mab-go/nmea/internal/segment"
	"github.com/mab-go/nmea/sentence"
)

// RMC represents an RMC (Recommended Minimum Specific GNSS Data) sentence.
//
// Elements [0] to [11] (the NMEA 2.0 form) are required: Mode (NMEA 2.3) and NavStatus (NMEA 4.10)
// are trailing fields that older receivers omit, and they are left at their zero values when
// absent. Some receivers (e.g. Saab R4, Motorola T805) send a single magnetic variation element
// followed by the mode: a 12-element sentence whose element [11] is a Mode other than "E" (which
// is read as the direction "E") is read that way, with element [10] checked as an unsigned decimal
// and MagneticVariation absent. Receivers leave most fields empty until they have a fix (DataStatus is then
// InvalidDataStatus), although some send a placeholder or last known position instead. Empty fields
// parse as absent Optional values, and empty enum fields as their zero values. Fields after element
// [13] are ignored.
type RMC struct {
	// Talker is the talker ID from element [0] in upper case, e.g. "GP" (GPS) or "GN" (GNSS).
	Talker string

	// FixTime is the UTC time of the fix. It is element [1], and is absent until the receiver
	// knows the time. When both FixTime and Date are valid, Date.V.Time(FixTime.V) combines them.
	FixTime sentence.Optional[sentence.NMEATime]

	// DataStatus indicates whether the data is valid (ValidDataStatus) or not, e.g. because the
	// receiver has no fix (InvalidDataStatus). It is element [2]; DataStatus(0) means it was empty.
	DataStatus sentence.DataStatus

	// Latitude is the latitude of the fix in decimal degrees (-90 to 90), negative in the southern
	// hemisphere. It is elements [3] (ddmm.mmmm) and [4] ("N" or "S"), and is absent when both
	// are empty, e.g. before the first fix.
	Latitude sentence.Optional[float64]

	// Longitude is the longitude of the fix in decimal degrees (-180 to 180), negative in the
	// western hemisphere. It is elements [5] (dddmm.mmmm) and [6] ("E" or "W"), and is absent
	// when both are empty, e.g. before the first fix.
	Longitude sentence.Optional[float64]

	// SpeedKnots is the speed over ground in knots (at least 0). It is element [7], and is absent
	// when the receiver has no fix.
	SpeedKnots sentence.Optional[float64]

	// Course is the course over ground in degrees true, 0 to 360 inclusive: some receivers (e.g.
	// Garmin) send 360.0 for due north. It is element [8], and is absent when the receiver has no
	// fix, and with many receivers when it is not moving.
	Course sentence.Optional[float64]

	// Date is the UTC date of the fix (Year is two digits; see [sentence.NMEADate.Time]). It is
	// element [9], and is absent until the receiver knows the date.
	Date sentence.Optional[sentence.NMEADate]

	// MagneticVariation is the magnetic variation in degrees (-180 to 180), positive to the east
	// and negative to the west. It is elements [10] (unsigned degrees) and [11] ("E" or "W"). It is
	// absent when element [10] is empty, as most receivers send it (element [11] must then be
	// empty, "E" or "W"); when element [10] is above 180, which some receivers (e.g. Caterpillar
	// MS352, "999.9") send when it is not available; and in the single-element form described
	// above.
	MagneticVariation sentence.Optional[float64]

	// Mode is the positioning system mode indicator. It is element [12], which was added in NMEA
	// 2.3, or element [11] in the single magnetic variation element form described above; Mode(0)
	// means it was empty or absent.
	Mode sentence.Mode

	// NavStatus is the navigational status indicator. It is element [13], which was added in NMEA
	// 4.10; most receivers always send InvalidNavStatus ("V"). NavStatus(0) means it was empty or
	// absent.
	NavStatus NavStatus
}

// TalkerID returns r.Talker, the talker ID of the sentence (e.g. "GP").
func (r RMC) TalkerID() string {
	return r.Talker
}

// SentenceType returns "RMC".
func (RMC) SentenceType() string {
	return "RMC"
}

// Ensure that RMC implements the NMEASentence interface.
var _ sentence.NMEASentence = RMC{}

// Parse parses an RMC sentence from any talker, with or without the trailing fields that NMEA 2.3
// and 4.10 added. A trailing line terminator is ignored. See the sentence package for the errors
// it returns.
func Parse(s string) (*RMC, error) {
	var p segment.Parser
	if err := p.Parse(s); err != nil {
		return nil, err
	}

	rmc := &RMC{
		Talker:     p.Address("RMC"),
		FixTime:    p.OptionalTime(1),
		DataStatus: segment.Enum[sentence.DataStatus](&p, 2, "a DataStatus"),
		Latitude:   p.Latitude(3, 4),
		Longitude:  p.Longitude(5, 6),
		SpeedKnots: p.OptionalFloat(7, 0, math.Inf(1)),
		Course:     p.OptionalFloat(8, 0, 360),
		Date:       p.OptionalDate(9),
	}

	n := p.SegmentCount()
	if n == 12 && isModeNotDirection(p.Raw(11)) {
		p.OptionalFloat(10, 0, math.Inf(1)) // a variation without a direction: checked, then dropped
		rmc.Mode = segment.Enum[sentence.Mode](&p, 11, "a Mode")
	} else {
		rmc.MagneticVariation = p.Signed(10, 11, "E", "W")
		if math.Abs(rmc.MagneticVariation.V) > 180 {
			rmc.MagneticVariation = sentence.Optional[float64]{} // "not available", e.g. 999.9
		}

		if n > 12 {
			rmc.Mode = segment.Enum[sentence.Mode](&p, 12, "a Mode")
		}
	}

	if n > 13 {
		rmc.NavStatus = segment.Enum[NavStatus](&p, 13, "a NavStatus")
	}

	if err := p.Err(); err != nil {
		return nil, err
	}

	return rmc, nil
}

// isModeNotDirection reports whether s, element [11] of a 12-element sentence, is a Mode and not a
// magnetic variation direction: that is, whether the receiver sent a single magnetic variation
// element followed by the mode.
func isModeNotDirection(s string) bool {
	var m sentence.Mode

	return s != "" && !strings.EqualFold(s, "E") && !strings.EqualFold(s, "W") && m.UnmarshalText([]byte(s)) == nil
}

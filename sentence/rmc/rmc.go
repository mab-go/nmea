// Package rmc parses RMC (Recommended Minimum Specific GNSS Data) sentences, which report the
// time, date, position, speed, and course of a fix, from any talker (e.g. "$GPRMC" or "$GNRMC").
package rmc // import "github.com/mab-go/nmea/sentence/rmc"

import (
	"math"

	"github.com/mab-go/nmea/internal/segment"
	"github.com/mab-go/nmea/sentence"
)

// RMC represents an RMC (Recommended Minimum Specific GNSS Data) sentence.
//
// Elements [0] to [11] (the NMEA 2.0 form) are required: Mode (NMEA 2.3) and NavStatus (NMEA 4.10)
// are trailing fields that older receivers omit, and they are left at their zero values when
// absent. Receivers leave most fields empty until they have a fix (DataStatus is then
// InvalidDataStatus), although some send a placeholder or last known position instead. Empty fields
// parse as absent Optional values, and empty enum fields as their zero values. Fields after element
// [13] are ignored.
type RMC struct {
	// Talker is the talker ID from element [0] in upper case, e.g. "GP" (GPS) or "GN" (GNSS).
	Talker string

	// FixTime is the UTC time of the fix. It is element [1], and is absent until the receiver
	// knows the time. Use Date.V.Time(FixTime.V) to combine it with Date.
	FixTime sentence.Optional[sentence.NMEATime]

	// DataStatus indicates whether the data is valid (ValidDataStatus) or not, e.g. because the
	// receiver has no fix (InvalidDataStatus). It is element [2]; DataStatus(0) means it was empty.
	DataStatus sentence.DataStatus

	// Latitude is the latitude of the fix in decimal degrees (-90 to 90), negative in the southern
	// hemisphere. It is elements [3] ((d)ddmm.mmmm) and [4] ("N" or "S"), and is absent when both
	// are empty, e.g. before the first fix.
	Latitude sentence.Optional[float64]

	// Longitude is the longitude of the fix in decimal degrees (-180 to 180), negative in the
	// western hemisphere. It is elements [5] ((d)ddmm.mmmm) and [6] ("E" or "W"), and is absent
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
	// and negative to the west. It is elements [10] (unsigned degrees) and [11] ("E" or "W"), and is
	// absent when both are empty, as most receivers send them.
	MagneticVariation sentence.Optional[float64]

	// Mode is the positioning system mode indicator. It is element [12], which was added in NMEA
	// 2.3; Mode(0) means it was empty or absent.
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
		Talker:            p.Address("RMC"),
		FixTime:           p.OptionalTime(1),
		DataStatus:        segment.Enum(&p, 2, "a DataStatus", sentence.DataStatusString),
		Latitude:          p.Latitude(3, 4),
		Longitude:         p.Longitude(5, 6),
		SpeedKnots:        p.OptionalFloat(7, 0, math.Inf(1)),
		Course:            p.OptionalFloat(8, 0, 360),
		Date:              p.OptionalDate(9),
		MagneticVariation: p.Signed(10, 11, 180, "E", "W"),
	}

	n := p.SegmentCount()
	if n > 12 {
		rmc.Mode = segment.Enum(&p, 12, "a Mode", sentence.ModeString)
	}

	if n > 13 {
		rmc.NavStatus = segment.Enum(&p, 13, "a NavStatus", NavStatusString)
	}

	if err := p.Err(); err != nil {
		return nil, err
	}

	return rmc, nil
}

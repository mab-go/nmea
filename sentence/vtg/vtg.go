// Package vtg parses VTG (Course Over Ground and Ground Speed) sentences, which report the
// direction and speed of travel over the ground, from any talker (e.g. "$GPVTG" or "$GNVTG").
package vtg // import "github.com/mab-go/nmea/sentence/vtg"

import (
	"math"

	"github.com/mab-go/nmea/internal/segment"
	"github.com/mab-go/nmea/sentence"
)

// VTG represents a VTG (Course Over Ground and Ground Speed) sentence.
//
// Elements [0] to [8] are required: four values, each followed by its unit letter ("T", "M", "N",
// and "K"), which may be empty. Receivers leave values empty when they are not available (some, such
// as the u-blox LEA-5Q before a fix, leave the unit letters empty too), and empty values parse as
// absent Optional values. Mode is a trailing field that receivers older than NMEA 2.3 omit; it is
// left at its zero value when absent. Fields after element [9] are ignored.
//
// The legacy NMEA 1.x form without unit letters ("$GPVTG,054.7,034.4,005.5,010.2") is not
// supported. It has only five elements, so it is always rejected: usually at element [2], where its
// magnetic course is not the unit letter "T", and otherwise for a wrong unit letter at element [4]
// or too few segments.
type VTG struct {
	// Talker is the talker ID from element [0] in upper case, e.g. "GP" (GPS) or "GN" (GNSS).
	Talker string

	// TrueCourse is the course over ground in degrees relative to true north, 0 to 360. It is
	// element [1]; element [2], its reference, must be "T" or empty. It is absent when the
	// receiver has no course, e.g. before a fix or when it is moving too slowly to determine one.
	TrueCourse sentence.Optional[float64]

	// MagneticCourse is the course over ground in degrees relative to magnetic north, 0 to 360.
	// It is element [3]; element [4], its reference, must be "M" or empty. It is absent when the
	// receiver has no course or does not know the magnetic variation; many receivers always leave
	// it empty.
	MagneticCourse sentence.Optional[float64]

	// SpeedKnots is the speed over ground in knots (at least 0). It is element [5]; element [6],
	// its unit, must be "N" or empty. It is absent when the receiver has no speed, e.g. before a
	// fix.
	SpeedKnots sentence.Optional[float64]

	// SpeedKmh is the speed over ground in kilometers per hour (at least 0). It is element [7];
	// element [8], its unit, must be "K" or empty. It is absent when the receiver has no speed,
	// e.g. before a fix.
	SpeedKmh sentence.Optional[float64]

	// Mode is the positioning system mode indicator. It is element [9], which was added in NMEA
	// 2.3; it is zero when the sentence omits it or leaves it empty.
	Mode sentence.Mode
}

// TalkerID returns v.Talker, the talker ID of the sentence (e.g. "GP").
func (v VTG) TalkerID() string {
	return v.Talker
}

// SentenceType returns "VTG".
func (VTG) SentenceType() string {
	return "VTG"
}

// Ensure that VTG implements the NMEASentence interface.
var _ sentence.NMEASentence = VTG{}

// Parse parses a VTG sentence from any talker, with or without the mode indicator added in NMEA
// 2.3. A trailing line terminator is ignored. See the sentence package for the errors it returns.
func Parse(s string) (*VTG, error) {
	var p segment.Parser
	if err := p.Parse(s); err != nil {
		return nil, err
	}

	inf := math.Inf(1)
	vtg := &VTG{
		Talker:         p.Address("VTG"),
		TrueCourse:     p.Measure(1, 2, "T", 0, 360),
		MagneticCourse: p.Measure(3, 4, "M", 0, 360),
		SpeedKnots:     p.Measure(5, 6, "N", 0, inf),
		SpeedKmh:       p.Measure(7, 8, "K", 0, inf),
	}

	if p.SegmentCount() > 9 {
		vtg.Mode = segment.Enum(&p, 9, "a Mode", sentence.ModeString)
	}

	if err := p.Err(); err != nil {
		return nil, err
	}

	return vtg, nil
}

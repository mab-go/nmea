// Package gll parses GLL (Geographic Position - Latitude/Longitude) sentences, which report a
// position and the time it was fixed, from any talker (e.g. "$GPGLL" or "$GNGLL").
package gll // import "github.com/mab-go/nmea/sentence/gll"

import (
	"github.com/mab-go/nmea/internal/segment"
	"github.com/mab-go/nmea/sentence"
)

// GLL represents a GLL (Geographic Position - Latitude/Longitude) sentence.
//
// Only the position (elements [1] to [4]) is present in every version of NMEA: FixTime,
// DataStatus, and Mode are trailing fields that older receivers omit, and they are left at their
// zero values when absent. Receivers leave the position empty until they have a fix (DataStatus is
// then InvalidDataStatus). Fields after element [7] are ignored.
type GLL struct {
	// Talker is the talker ID from element [0] in upper case, e.g. "GP" (GPS) or "GN" (GNSS).
	Talker string

	// Latitude is the latitude of the fix in decimal degrees (-90 to 90), negative in the southern
	// hemisphere. It is elements [1] (ddmm.mmmm) and [2] ("N" or "S"), and is absent when both are
	// empty, e.g. before the first fix.
	Latitude sentence.Optional[float64]

	// Longitude is the longitude of the fix in decimal degrees (-180 to 180), negative in the
	// western hemisphere. It is elements [3] (dddmm.mmmm) and [4] ("E" or "W"), and is absent when
	// both are empty, e.g. before the first fix.
	Longitude sentence.Optional[float64]

	// FixTime is the UTC time of the fix. It is element [5], and is absent when it is empty (until
	// the receiver knows the time) or when the receiver omits it, as some older ones (such as the
	// Garmin 65) do.
	FixTime sentence.Optional[sentence.NMEATime]

	// DataStatus indicates whether the position is valid. It is element [6]; older receivers omit
	// it, and DataStatus(0) means it was empty or absent.
	DataStatus sentence.DataStatus

	// Mode is the positioning system mode indicator. It is element [7], which was added in NMEA 2.3;
	// Mode(0) means it was empty or absent.
	Mode sentence.Mode
}

// TalkerID returns g.Talker, the talker ID of the sentence (e.g. "GP").
func (g GLL) TalkerID() string {
	return g.Talker
}

// SentenceType returns "GLL".
func (GLL) SentenceType() string {
	return "GLL"
}

// Ensure that GLL implements the NMEASentence interface.
var _ sentence.NMEASentence = GLL{}

// Parse parses a GLL sentence from any talker, with or without the trailing fields that older
// NMEA versions omit. A trailing line terminator is ignored. See the sentence package for the
// errors it returns.
func Parse(s string) (*GLL, error) {
	var p segment.Parser
	if err := p.Parse(s); err != nil {
		return nil, err
	}

	gll := &GLL{
		Talker:    p.Address("GLL"),
		Latitude:  p.Latitude(1, 2),
		Longitude: p.Longitude(3, 4),
	}

	n := p.SegmentCount()
	if n > 5 {
		gll.FixTime = p.OptionalTime(5)
	}

	if n > 6 {
		gll.DataStatus = segment.Enum[sentence.DataStatus](&p, 6, "a DataStatus")
	}

	if n > 7 {
		gll.Mode = segment.Enum[sentence.Mode](&p, 7, "a Mode")
	}

	if err := p.Err(); err != nil {
		return nil, err
	}

	return gll, nil
}

// Package gga parses GGA (Global Positioning System Fix Data) sentences, which report the time,
// position, and quality of a fix, from any talker (e.g. "$GPGGA" or "$GNGGA").
package gga // import "github.com/mab-go/nmea/sentence/gga"

import (
	"math"

	"github.com/mab-go/nmea/internal/segment"
	"github.com/mab-go/nmea/sentence"
)

// GGA represents a GGA (Global Positioning System Fix Data) sentence.
//
// Elements [0] to [13] are required; element [14] is read only if present, because some receivers
// (e.g. Saab R4) omit it. Receivers leave most fields empty until they have a fix (FixQuality is
// then InvalidFixQuality). Empty fields parse as absent Optional values, and an empty FixQuality as
// FixQuality(0). Fields after element [14] are ignored.
type GGA struct {
	// Talker is the talker ID from element [0] in upper case, e.g. "GP" (GPS) or "GN" (GNSS).
	Talker string

	// FixTime is the UTC time of the fix. It is element [1], and is absent until the receiver
	// knows the time.
	FixTime sentence.Optional[sentence.NMEATime]

	// Latitude is the latitude of the fix in decimal degrees (-90 to 90), negative in the southern
	// hemisphere. It is elements [2] (ddmm.mmmm) and [3] ("N" or "S"), and is absent when both are
	// empty, e.g. before the first fix.
	Latitude sentence.Optional[float64]

	// Longitude is the longitude of the fix in decimal degrees (-180 to 180), negative in the
	// western hemisphere. It is elements [4] (dddmm.mmmm) and [5] ("E" or "W"), and is absent when
	// both are empty, e.g. before the first fix.
	Longitude sentence.Optional[float64]

	// FixQuality indicates the type of fix. It is element [6]; FixQuality(0) means it was empty.
	FixQuality FixQuality

	// SatCount is the number of satellites used in the fix (at least 0). It is element [7], and is
	// absent when the receiver leaves it empty (some do before the first fix).
	SatCount sentence.Optional[int]

	// HDOP is the horizontal dilution of precision (at least 0). It is element [8], and is absent
	// when the receiver has no fix.
	HDOP sentence.Optional[float64]

	// Altitude is the altitude of the antenna above mean sea level, in meters. It is element [9];
	// element [10], its unit, must be "M" or empty. It is absent when the receiver has no fix.
	Altitude sentence.Optional[float64]

	// GeoidHeight is the height of the geoid (mean sea level) above the WGS84 ellipsoid, in meters
	// (negative if the geoid is below the ellipsoid). It is element [11]; element [12], its unit,
	// must be "M" or empty. It is absent when the receiver has no fix or does not report it.
	GeoidHeight sentence.Optional[float64]

	// DGPSUpdateAge is the time since the last differential correction, in seconds (at least 0).
	// It is element [13], and is usually absent when no differential correction is used.
	DGPSUpdateAge sentence.Optional[float64]

	// DGPSStationID is the ID of the differential reference station, 0 to 4095: NMEA gives 0 to
	// 1023, but RTK receivers report RTCM 3 reference station IDs, which go up to 4095. It is
	// element [14], and is usually absent when no differential correction is used, or when the
	// receiver omits element [14].
	DGPSStationID sentence.Optional[int]
}

// TalkerID returns g.Talker, the talker ID of the sentence (e.g. "GP").
func (g GGA) TalkerID() string {
	return g.Talker
}

// SentenceType returns "GGA".
func (GGA) SentenceType() string {
	return "GGA"
}

// Ensure that GGA implements the NMEASentence interface.
var _ sentence.NMEASentence = GGA{}

// Parse parses a GGA sentence from any talker. A trailing line terminator is ignored. See the
// sentence package for the errors it returns.
func Parse(s string) (*GGA, error) {
	var p segment.Parser
	if err := p.Parse(s); err != nil {
		return nil, err
	}

	inf := math.Inf(1)
	gga := &GGA{
		Talker:        p.Address("GGA"),
		FixTime:       p.OptionalTime(1),
		Latitude:      p.Latitude(2, 3),
		Longitude:     p.Longitude(4, 5),
		FixQuality:    segment.Enum[FixQuality](&p, 6, "a FixQuality"),
		SatCount:      p.OptionalInt(7, 0, math.MaxInt),
		HDOP:          p.OptionalFloat(8, 0, inf),
		Altitude:      p.Measure(9, 10, "M", -inf, inf),
		GeoidHeight:   p.Measure(11, 12, "M", -inf, inf),
		DGPSUpdateAge: p.OptionalFloat(13, 0, inf),
	}

	if p.SegmentCount() > 14 {
		gga.DGPSStationID = p.OptionalInt(14, 0, 4095)
	}

	if err := p.Err(); err != nil {
		return nil, err
	}

	return gga, nil
}

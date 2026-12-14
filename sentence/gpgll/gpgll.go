// Package gpgll contains data structures and functions related to NMEA sentences
// of type "GPGLL".
package gpgll // import "github.com/mab-go/nmea/sentence/gpgll"

import (
	"github.com/mab-go/nmea/sentence"
)

// GPGLL represents an NMEA input of type "$GPGLL". It contains a position fix location (latitude
// and longitude), the time of the position fix, and the fix status.
//
// Receivers leave the position fields empty until they have a fix (DataStatus is then
// InvalidDataStatus). An empty numeric field is reported as 0 and an empty enum field as its zero
// value (e.g. NorthSouth(0), which matches no named constant).
type GPGLL struct {
	// Latitude is the "latitude" component of a GPS fix. The format is (d)ddmm.mmmmmmm. For
	// example, the value 5106.7198674 represents a latitude value of 51° 6.7198674'. It is element
	// [1] of a GPGLL input.
	Latitude float64

	// NorthSouth indicates the hemisphere in which the latitude value resides. It is element [2] of
	// a GPGLL input.
	NorthSouth NorthSouth

	// Longitude is the "longitude" component of a GPS fix. The format is (d)ddmm.mmmm. For example,
	// the value 11402.3587526 represents a longitude value of 114° 2.3587526'. It is element [3] of
	// a GPGLL input.
	Longitude float64

	// EastWest indicates the hemisphere in which the longitude value resides. It is element [4] of
	// a GPGLL input.
	EastWest EastWest

	// FixTime is the time at which the GPS fix was acquired (typically UTC). It is element [5] of
	// a GPGLL input. An empty or absent time field (some older receivers, such as the Garmin 65,
	// omit it) yields a zero [sentence.NMEATime] without error. Wire format and validation: see
	// [sentence.NMEATime].
	FixTime sentence.NMEATime

	// DataStatus represents the status of the GPS fix. It can be either "A" (valid) or "V"
	// (invalid). It is element [6] of a GPGLL input. It is DataStatus(0) for sentences from older
	// receivers that omit it.
	DataStatus DataStatus

	// Mode indicates the operating mode of a positioning system. It is element [7] of a GPGLL
	// input. The field was added in NMEA 2.3; it is Mode(0) for sentences from older receivers,
	// which omit it.
	Mode Mode
}

// GetSentenceType returns the type of NMEA input represented by the struct GPGLL. It always
// returns "GPGLL". It represents element [0] of a GPGLL input.
func (g GPGLL) GetSentenceType() string {
	return "GPGLL"
}

// Ensure that GPGLL properly implements the NMEASentence interface
var _ sentence.NMEASentence = GPGLL{}

// Parse parses a GPGLL input string and returns a pointer to a GPGLL struct (or an error if the
// input is invalid). Only the position (elements [1]-[4]) is required: FixTime, DataStatus, and
// Mode are trailing fields that older receivers omit, and they are left at their zero values when
// absent. A trailing line terminator is ignored. See [sentence.ErrMalformedSentence],
// [sentence.ErrChecksumMismatch], [sentence.ErrUnexpectedType], and [sentence.ParsingError] for the
// errors it can return.
func Parse(s string) (*GPGLL, error) {
	segments := &SegmentParser{}
	if err := segments.Parse(s); err != nil {
		return nil, err
	}

	segments.RequireType("GPGLL")
	gpgll := &GPGLL{
		Latitude:   segments.AsFloat64(1),
		NorthSouth: segments.AsNorthSouth(2),
		Longitude:  segments.AsFloat64(3),
		EastWest:   segments.AsEastWest(4),
	}

	// Trailing fields that older receivers omit (Mode, for example, was added in NMEA 2.3)
	n := segments.SegmentCount()
	if n > 5 {
		gpgll.FixTime = segments.AsNMEATime(5)
	}
	if n > 6 {
		gpgll.DataStatus = segments.AsDataStatus(6)
	}
	if n > 7 {
		gpgll.Mode = segments.AsMode(7)
	}

	if err := segments.Err(); err != nil {
		return nil, err
	}

	return gpgll, nil
}

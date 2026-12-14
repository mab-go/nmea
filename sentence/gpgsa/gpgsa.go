// Package gpgsa contains data structures and functions related to NMEA sentences
// of type "GPGSA".
package gpgsa // import "github.com/mab-go/nmea/sentence/gpgsa"

import (
	"github.com/mab-go/nmea/sentence"
)

// GPGSA represents an NMEA sentence of type "GPGSA".
//
// An empty numeric field is reported as 0 and an empty enum field as its zero value (e.g.
// FixMode(0), which matches no named constant). Fields beyond element [17], such as the system ID
// added in NMEA 4.10, are ignored.
type GPGSA struct {
	// SelectionMode indicates whether satellite selection is automatic or manual. It is element [1]
	// of a GPGSA sentence.
	SelectionMode SelectionMode

	// FixMode indicates whether the GPS fix is no fix, 2D, or 3D. It is element [2] of a GPGSA
	// sentence.
	FixMode FixMode

	// PRNs contains the PRN IDs of the satellites used in the solution. The 12 slots are
	// fixed-position; unused slots are 0. They are elements [3]–[14] of a GPGSA sentence. Some
	// receivers report SBAS and other satellites with IDs above 127 (e.g. WAAS PRN 135), hence int16.
	PRNs [12]int16

	// PDOP is the position dilution of precision. It is element [15] of a GPGSA sentence.
	PDOP float32

	// HDOP is the horizontal dilution of precision. It is element [16] of a GPGSA sentence.
	HDOP float32

	// VDOP is the vertical dilution of precision. It is element [17] of a GPGSA sentence.
	VDOP float32
}

// GetSentenceType returns the type of NMEA sentence represented by the struct GPGSA. It always
// returns "GPGSA". It represents element [0] of a GPGSA sentence.
func (g GPGSA) GetSentenceType() string {
	return "GPGSA"
}

// Ensure that GPGSA properly implements the NMEASentence interface
var _ sentence.NMEASentence = GPGSA{}

// Parse parses a GPGSA sentence string and returns a pointer to a GPGSA struct (or an error if
// the sentence is invalid). A trailing line terminator is ignored. See [sentence.ErrMalformedSentence],
// [sentence.ErrChecksumMismatch], [sentence.ErrUnexpectedType], and [sentence.ParsingError] for the
// errors it can return.
func Parse(s string) (*GPGSA, error) {
	segments := &SegmentParser{}
	if err := segments.Parse(s); err != nil {
		return nil, err
	}

	segments.RequireType("GPGSA")
	gpgsa := &GPGSA{
		SelectionMode: segments.AsSelectionMode(1),
		FixMode:       segments.AsFixMode(2),
		PRNs: [12]int16{
			segments.AsInt16(3),
			segments.AsInt16(4),
			segments.AsInt16(5),
			segments.AsInt16(6),
			segments.AsInt16(7),
			segments.AsInt16(8),
			segments.AsInt16(9),
			segments.AsInt16(10),
			segments.AsInt16(11),
			segments.AsInt16(12),
			segments.AsInt16(13),
			segments.AsInt16(14),
		},
		PDOP: segments.AsFloat32(15),
		HDOP: segments.AsFloat32(16),
		VDOP: segments.AsFloat32(17),
	}

	if err := segments.Err(); err != nil {
		return nil, err
	}

	return gpgsa, nil
}

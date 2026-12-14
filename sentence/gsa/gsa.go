// Package gsa parses GSA (GNSS DOP and Active Satellites) sentences, which report the fix mode,
// the satellites used in the fix, and the dilution of precision, from any talker (e.g. "$GPGSA" or
// "$GNGSA").
package gsa // import "github.com/mab-go/nmea/sentence/gsa"

import (
	"math"

	"github.com/mab-go/nmea/internal/segment"
	"github.com/mab-go/nmea/sentence"
)

// GSA represents a GSA (GNSS DOP and Active Satellites) sentence.
//
// Elements [0] to [17] are required. Empty fields parse as absent Optional values, and empty enum
// fields as their zero values. Fields after element [18] are ignored.
type GSA struct {
	// Talker is the talker ID from element [0] in upper case, e.g. "GP" (GPS) or "GN" (GNSS).
	Talker string

	// SelectionMode indicates whether the receiver selects satellites automatically or manually. It
	// is element [1].
	SelectionMode SelectionMode

	// FixMode indicates whether the fix is unavailable, 2D, or 3D. It is element [2].
	FixMode FixMode

	// PRNs holds the IDs (at least 1) of the satellites used in the fix, in order. They come from
	// the 12 fixed slots of elements [3] to [14], with empty slots skipped; PRNs is nil if all are
	// empty. Some receivers use IDs above 127, e.g. for SBAS or QZSS satellites.
	PRNs []int

	// PDOP is the position (3D) dilution of precision (at least 0). It is element [15].
	PDOP sentence.Optional[float64]

	// HDOP is the horizontal dilution of precision (at least 0). It is element [16].
	HDOP sentence.Optional[float64]

	// VDOP is the vertical dilution of precision (at least 0). It is element [17].
	VDOP sentence.Optional[float64]

	// SystemID identifies the constellation of the satellites in PRNs: 1 (GPS), 2 (GLONASS),
	// 3 (Galileo), 4 (BeiDou), 5 (QZSS), or 6 (NavIC); IDs up to 15 are accepted. NMEA writes it as
	// one hexadecimal digit, "1" to "F". It is element [18], which was added in NMEA 4.10.
	SystemID sentence.Optional[int]
}

// TalkerID returns g.Talker, the talker ID of the sentence (e.g. "GP").
func (g GSA) TalkerID() string {
	return g.Talker
}

// SentenceType returns "GSA".
func (GSA) SentenceType() string {
	return "GSA"
}

// Ensure that GSA implements the NMEASentence interface.
var _ sentence.NMEASentence = GSA{}

// Parse parses a GSA sentence from any talker, with or without the system ID added in NMEA 4.10.
// A trailing line terminator is ignored. See the sentence package for the errors it returns.
func Parse(s string) (*GSA, error) {
	var p segment.Parser
	if err := p.Parse(s); err != nil {
		return nil, err
	}

	gsa := &GSA{
		Talker:        p.Address("GSA"),
		SelectionMode: segment.Enum(&p, 1, "a SelectionMode", SelectionModeString),
		FixMode:       segment.Enum(&p, 2, "a FixMode", FixModeString),
	}

	for i := 3; i <= 14; i++ {
		if id := p.OptionalInt(i, 1, math.MaxInt); id.Valid {
			gsa.PRNs = append(gsa.PRNs, id.V)
		}
	}

	inf := math.Inf(1)
	gsa.PDOP = p.OptionalFloat(15, 0, inf)
	gsa.HDOP = p.OptionalFloat(16, 0, inf)
	gsa.VDOP = p.OptionalFloat(17, 0, inf)

	if p.SegmentCount() > 18 {
		gsa.SystemID = p.OptionalHexDigit(18, 1, 15)
	}

	if err := p.Err(); err != nil {
		return nil, err
	}

	return gsa, nil
}

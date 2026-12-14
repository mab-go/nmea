// Package gsa parses GSA (GNSS DOP and Active Satellites) sentences, which report the fix mode,
// the satellites used in the fix, and the dilution of precision, from any talker (e.g. "$GPGSA" or
// "$GNGSA").
package gsa // import "github.com/mab-go/nmea/sentence/gsa"

import (
	"math"
	"strings"

	"github.com/mab-go/nmea/internal/segment"
	"github.com/mab-go/nmea/sentence"
)

// GSA represents a GSA (GNSS DOP and Active Satellites) sentence.
//
// Elements [0] to [17] are required. Empty fields parse as absent Optional values, and empty enum
// fields as their zero values. A sentence of exactly 30 elements is read as having 24 PRN slots
// (elements [3] to [26]), as some receivers send (e.g. the NAVIOR-24 CH-4701): its DOPs are
// elements [27] to [29], and it has no SystemID. Otherwise, fields after element [18] are ignored.
type GSA struct {
	// Talker is the talker ID from element [0] in upper case, e.g. "GP" (GPS) or "GN" (GNSS).
	Talker string

	// SelectionMode indicates whether the receiver selects satellites automatically or manually. It
	// is element [1].
	SelectionMode SelectionMode

	// FixMode indicates whether the fix is unavailable, 2D, or 3D. It is element [2].
	FixMode FixMode

	// PRNs holds the IDs (at least 1) of the satellites used in the fix, in order. They come from
	// the 12 fixed slots of elements [3] to [14] (or the 24 slots described above), with empty
	// slots skipped; PRNs is nil if all are empty. Some receivers use IDs above 127, e.g. for SBAS
	// or QZSS satellites.
	PRNs []int

	// PDOP is the position (3D) dilution of precision (at least 0). It is element [15], and is
	// absent when the receiver has no fix.
	PDOP sentence.Optional[float64]

	// HDOP is the horizontal dilution of precision (at least 0). It is element [16], and is
	// absent when the receiver has no fix.
	HDOP sentence.Optional[float64]

	// VDOP is the vertical dilution of precision (at least 0). It is element [17], and is absent
	// when the receiver has no fix or only a 2D fix.
	VDOP sentence.Optional[float64]

	// SystemID identifies the constellation of the satellites in PRNs: 1 (GPS), 2 (GLONASS),
	// 3 (Galileo), 4 (BeiDou), 5 (QZSS), or 6 (NavIC), and 0 for QZSS from some Trimble receivers;
	// IDs up to 15 are accepted. NMEA writes it as one hexadecimal digit, "0" to "F". It is element
	// [18], which was added in NMEA 4.10, and is absent when the sentence has no element [18] or it
	// is empty. It is also absent when element [18] is a decimal number with a fraction, which
	// SiRF TriG receivers send there instead (e.g. "1.2").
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

// longFormSegments is the number of segments of a GSA sentence with 24 PRN slots.
const longFormSegments = 30

// Parse parses a GSA sentence from any talker, with or without the system ID added in NMEA 4.10.
// A trailing line terminator is ignored. See the sentence package for the errors it returns.
func Parse(s string) (*GSA, error) {
	var p segment.Parser
	if err := p.Parse(s); err != nil {
		return nil, err
	}

	gsa := &GSA{
		Talker:        p.Address("GSA"),
		SelectionMode: segment.Enum[SelectionMode](&p, 1, "a SelectionMode"),
		FixMode:       segment.Enum[FixMode](&p, 2, "a FixMode"),
	}

	n := p.SegmentCount()

	last := 14 // the last PRN slot
	if n == longFormSegments {
		last = longFormSegments - 4 // 24 PRN slots, followed by the DOPs
	}

	for i := 3; i <= last; i++ {
		if id := p.OptionalInt(i, 1, math.MaxInt); id.Valid {
			gsa.PRNs = append(gsa.PRNs, id.V)
		}
	}

	inf := math.Inf(1)
	gsa.PDOP = p.OptionalFloat(last+1, 0, inf)
	gsa.HDOP = p.OptionalFloat(last+2, 0, inf)
	gsa.VDOP = p.OptionalFloat(last+3, 0, inf)

	if n > 18 && n != longFormSegments {
		if strings.Contains(p.Raw(18), ".") {
			p.OptionalFloat(18, 0, inf) // SiRF TriG: a decimal, which is checked and dropped
		} else {
			gsa.SystemID = p.OptionalHexDigit(18, 0, 15)
		}
	}

	if err := p.Err(); err != nil {
		return nil, err
	}

	return gsa, nil
}

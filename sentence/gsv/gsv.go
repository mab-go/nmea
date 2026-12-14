// Package gsv parses GSV (GNSS Satellites in View) sentences, which list the satellites that a
// receiver can see, with the elevation, azimuth, and signal-to-noise ratio of each, from any talker
// (e.g. "$GPGSV" for GPS or "$GLGSV" for GLONASS satellites).
//
// A receiver reports its satellites in view as a group of 1 to 9 GSV sentences, sent one after
// another, each of which lists up to 4 satellites. Parse parses a single sentence. Combining the
// sentences of a group (collecting their Satellites until MessageNumber reaches TotalMessages) is
// out of the scope of this package and is left to the caller.
package gsv // import "github.com/mab-go/nmea/sentence/gsv"

import (
	"fmt"
	"math"

	"github.com/mab-go/nmea/internal/segment"
	"github.com/mab-go/nmea/sentence"
)

// GSV represents a GSV (GNSS Satellites in View) sentence: one sentence of a group that lists the
// satellites in view.
//
// Elements [1] to [3] are required. They are followed by 0 to 4 satellite blocks of 4 elements
// each (see SatelliteInfo) and, since NMEA 4.10, by a signal ID. The number of elements after
// element [3] tells them apart: a multiple of 4 is blocks only, and one more than a multiple of 4
// is blocks followed by the signal ID. Any other count ends in a partial block, which is an error,
// and so is a fifth block (see Parse): unlike most sentences, a GSV sentence with extra trailing
// elements is rejected, because they cannot be told apart from satellite blocks.
//
// A receiver with no satellites in view sends a single sentence with no blocks, such as
// "$GPGSV,1,1,00*79" (or "$GQGSV,1,1,00,1*65" with a signal ID).
type GSV struct {
	// Talker is the talker ID from element [0] in upper case. It identifies the constellation of
	// the satellites listed, e.g. "GP" (GPS), "GL" (GLONASS), "GA" (Galileo), "GB" or "BD"
	// (BeiDou), or "GQ" (QZSS).
	Talker string

	// TotalMessages is the number of sentences in the group, 1 to 9. It is element [1] and is
	// never empty.
	TotalMessages int

	// MessageNumber is the number of this sentence within its group, 1 to TotalMessages. It is
	// element [2] and is never empty.
	MessageNumber int

	// SatellitesInView is the total number of satellites in view in the whole group (at least 0).
	// It is element [3] and is never empty. It is not checked against the number of satellites
	// that the sentences list.
	SatellitesInView int

	// Satellites holds the satellites listed by this sentence, in order. Each is a block of 4
	// elements, and there are 0 to 4 blocks, starting at element [4]. A block whose 4 elements are
	// all empty is skipped, so Satellites holds at most 4 entries and is nil if the sentence lists
	// no satellites.
	Satellites []SatelliteInfo

	// SignalID identifies the signal whose SNRs the sentence reports, 0 to 15; its meaning depends
	// on the constellation (e.g. for GPS, 1 is L1 C/A and 0 is all signals). It is the element
	// after the satellite blocks, which was added in NMEA 4.10, and is absent when the sentence has
	// no such element or it is empty. NMEA writes it as one hexadecimal digit, "0" to "F" (either
	// case), and receivers do send "A" to "F": u-blox F9 and ST Teseo receivers send "B" for BeiDou
	// B2I.
	SignalID sentence.Optional[int]
}

// SatelliteInfo describes one satellite in view: one satellite block of a GSV sentence. The block
// at position n (0 to 3) in the sentence is elements [4+4n] to [7+4n]; n can differ from the
// index of the satellite in GSV.Satellites when an earlier block is empty.
type SatelliteInfo struct {
	// ID is the satellite ID (PRN), at least 1. It is element [4+4n] and is never empty when
	// another element of its block is present. Its numbering depends on the constellation, and
	// there is no upper bound: besides GPS (1 to 32), IDs such as 65 to 96 (GLONASS), 120 to 158
	// (SBAS), and 193 to 202 (QZSS) occur.
	ID int

	// Elevation is the elevation of the satellite above the horizon, in degrees, 0 to 90. It is
	// element [5+4n], and is absent when the receiver does not know where the satellite is.
	Elevation sentence.Optional[int]

	// Azimuth is the azimuth of the satellite, in degrees from true north, 0 to 359. It is element
	// [6+4n], and is absent when the receiver does not know where the satellite is.
	Azimuth sentence.Optional[int]

	// SNR is the signal-to-noise ratio (C/N0) of the satellite's signal, in dB-Hz, 0 to 99. It is
	// element [7+4n], and is absent when the satellite is not being tracked.
	SNR sentence.Optional[int]
}

// TalkerID returns g.Talker, the talker ID of the sentence (e.g. "GP").
func (g GSV) TalkerID() string {
	return g.Talker
}

// SentenceType returns "GSV".
func (GSV) SentenceType() string {
	return "GSV"
}

// Ensure that GSV implements the NMEASentence interface.
var _ sentence.NMEASentence = GSV{}

// The layout of the satellite blocks.
const (
	firstBlock = 4 // the element at which the first satellite block starts
	blockSize  = 4 // the number of elements in a satellite block
	maxBlocks  = 4 // the largest number of satellite blocks in a sentence
)

// The error messages for satellite blocks.
const (
	msgEmptyID   = "must not be empty when the rest of its satellite block is present"
	msgFifth     = "must not start a fifth satellite block: a GSV sentence lists at most 4 satellites"
	msgPartialFn = "must start a satellite block of 4 segments, but only %d segments remain"
)

// Parse parses one GSV sentence from any talker, with or without the signal ID added in NMEA
// 4.10. A trailing line terminator is ignored. See the sentence package for the errors it returns.
//
// Besides the errors for each element, Parse checks the layout of the satellite blocks. Each of
// these errors is a *sentence.ParsingError whose message is:
//
//   - for a block with an empty ID but another element present, at its ID: "must not be empty
//     when the rest of its satellite block is present";
//   - for a partial block of 2 or 3 elements, at its first element: "must start a satellite block
//     of 4 segments, but only 2 segments remain" (or 3);
//   - for anything after 4 blocks other than a single signal ID, at element [20]: "must not start
//     a fifth satellite block: a GSV sentence lists at most 4 satellites".
func Parse(s string) (*GSV, error) {
	var p segment.Parser
	if err := p.Parse(s); err != nil {
		return nil, err
	}

	gsv := &GSV{Talker: p.Address("GSV")}
	gsv.TotalMessages = p.RequiredInt(1, 1, 9)
	gsv.MessageNumber = p.RequiredInt(2, 1, max(gsv.TotalMessages, 1)) // a no-op if [1] failed
	gsv.SatellitesInView = p.RequiredInt(3, 0, math.MaxInt)
	gsv.Satellites, gsv.SignalID = satellites(&p)

	if err := p.Err(); err != nil {
		return nil, err
	}

	return gsv, nil
}

// satellites reads the satellite blocks and the signal ID that follow element [3] of p, and checks
// their layout (see Parse). Blocks are read before the layout is checked, so that errors are
// recorded in the order of their elements.
func satellites(p *segment.Parser) ([]SatelliteInfo, sentence.Optional[int]) {
	n := p.SegmentCount()
	k := max(n-firstBlock, 0) // the number of elements after the fixed ones
	blocks, rest := k/blockSize, k%blockSize

	var sats []SatelliteInfo

	for b := range min(blocks, maxBlocks) {
		if sat, ok := block(p, firstBlock+blockSize*b); ok {
			sats = append(sats, sat)
		}
	}

	switch {
	case k > maxBlocks*blockSize+1:
		p.Fail(firstBlock+maxBlocks*blockSize, msgFifth)
	case rest > 1:
		p.Fail(firstBlock+blockSize*blocks, fmt.Sprintf(msgPartialFn, rest))
	case rest == 1:
		return sats, p.OptionalHexDigit(n-1, 0, 15)
	}

	return sats, sentence.Optional[int]{}
}

// block reads the satellite block that starts at element i of p. It returns false if all four
// elements of the block are empty, or if its ID is empty when another element is present (which
// it records as an error).
func block(p *segment.Parser, i int) (SatelliteInfo, bool) {
	if p.Raw(i) == "" {
		if p.Raw(i+1) != "" || p.Raw(i+2) != "" || p.Raw(i+3) != "" {
			p.Fail(i, msgEmptyID)
		}

		return SatelliteInfo{}, false
	}

	return SatelliteInfo{
		ID:        p.RequiredInt(i, 1, math.MaxInt),
		Elevation: p.OptionalInt(i+1, 0, 90),
		Azimuth:   p.OptionalInt(i+2, 0, 359),
		SNR:       p.OptionalInt(i+3, 0, 99),
	}, true
}

package gpgsa

import (
	"github.com/mab-go/nmea/sentence"
)

// SegmentParser extends sentence.SegmentParser to provide GPGSA-specific segment parsing methods.
// Errors from these methods are recorded in the embedded sentence.SegmentParser, so the "first
// error wins" rule and Err apply to them as well.
type SegmentParser struct {
	sentence.SegmentParser
}

// AsSelectionMode parses the sentence segment at the specified index as a SelectionMode value. If
// p.Err() is not nil, this function returns SelectionMode(0) and leaves the error unchanged. An
// empty segment returns SelectionMode(0) with no error.
func (p *SegmentParser) AsSelectionMode(i int8) SelectionMode {
	return sentence.AsEnum(&p.SegmentParser, i, "a SelectionMode", SelectionModeString)
}

// AsFixMode parses the sentence segment at the specified index as a FixMode value. If p.Err() is
// not nil, this function returns FixMode(0) and leaves the error unchanged. An empty segment
// returns FixMode(0) with no error.
func (p *SegmentParser) AsFixMode(i int8) FixMode {
	return sentence.AsEnum(&p.SegmentParser, i, "a FixMode", FixModeString)
}

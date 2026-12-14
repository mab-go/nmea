package gpgga

import (
	"github.com/mab-go/nmea/sentence"
)

// SegmentParser extends sentence.SegmentParser to provide GPGGA-specific segment parsing methods.
// Errors from these methods are recorded in the embedded sentence.SegmentParser, so the "first
// error wins" rule and Err apply to them as well.
type SegmentParser struct {
	sentence.SegmentParser
}

// AsNorthSouth parses the sentence segment at the specified index as a NorthSouth value. If p.Err()
// is not nil, this function returns NorthSouth(0) and leaves the error unchanged. An empty segment
// returns NorthSouth(0) with no error.
func (p *SegmentParser) AsNorthSouth(i int8) NorthSouth {
	return sentence.AsEnum(&p.SegmentParser, i, "a NorthSouth", NorthSouthString)
}

// AsEastWest parses the sentence segment at the specified index as an EastWest value. If p.Err() is
// not nil, this function returns EastWest(0) and leaves the error unchanged. An empty segment
// returns EastWest(0) with no error.
func (p *SegmentParser) AsEastWest(i int8) EastWest {
	return sentence.AsEnum(&p.SegmentParser, i, "an EastWest", EastWestString)
}

// AsFixQuality parses the sentence segment at the specified index as a FixQuality value. If p.Err()
// is not nil, this function returns FixQuality(0) and leaves the error unchanged. An empty segment
// returns FixQuality(0) with no error.
func (p *SegmentParser) AsFixQuality(i int8) FixQuality {
	return sentence.AsEnum(&p.SegmentParser, i, "a FixQuality", FixQualityString)
}

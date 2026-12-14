// Package nmea parses NMEA 0183 sentences: the text protocol that GPS and other GNSS receivers use
// to report position, time, and satellite data.
//
// Parse accepts a sentence of any supported type and returns its typed value. Each sentence
// package (such as sentence/gga) parses one type, and the sentence package documents what they
// have in common, including the errors they return.
package nmea // import "github.com/mab-go/nmea"

import (
	"fmt"
	"strings"

	"github.com/mab-go/nmea/internal/segment"
	"github.com/mab-go/nmea/sentence"
	"github.com/mab-go/nmea/sentence/gga"
	"github.com/mab-go/nmea/sentence/gll"
	"github.com/mab-go/nmea/sentence/gsa"
	"github.com/mab-go/nmea/sentence/gsv"
	"github.com/mab-go/nmea/sentence/rmc"
	"github.com/mab-go/nmea/sentence/vtg"
)

// parsers maps each supported sentence formatter to the Parse function of its package.
var parsers = map[string]func(string) (sentence.NMEASentence, error){
	"GGA": adapt(gga.Parse),
	"GLL": adapt(gll.Parse),
	"GSA": adapt(gsa.Parse),
	"GSV": adapt(gsv.Parse),
	"RMC": adapt(rmc.Parse),
	"VTG": adapt(vtg.Parse),
}

// Parse parses an NMEA sentence of any supported type, from any talker, and returns a pointer to
// its typed value: a *gga.GGA, *gll.GLL, *gsa.GSA, *gsv.GSV, *rmc.RMC, or *vtg.VTG. A trailing
// line terminator is ignored.
//
// Parse verifies the framing and checksum of s before it looks at the sentence type, so a corrupted
// line returns an error that wraps [sentence.ErrMalformedSentence] or
// [sentence.ErrChecksumMismatch] whatever its type. A valid sentence of a type this module does not
// parse, including any proprietary ("$P...") sentence and any encapsulation ("!...") sentence such
// as an AIS message, returns an error that wraps [sentence.ErrUnsupportedType]. Otherwise Parse
// returns the result of the sentence package's Parse function. On error, the returned NMEASentence
// is nil.
//
//nolint:ireturn // Parse returns one of several concrete types by design.
func Parse(s string) (sentence.NMEASentence, error) {
	if err := sentence.VerifyChecksum(s); err != nil {
		return nil, err
	}

	address := s[1:] // VerifyChecksum guarantees the start delimiter and a "*"
	address = address[:strings.IndexAny(address, ",*")]

	if s[0] != '$' {
		address = s[:1] + address // e.g. "!AIVDM"
	} else if segment.IsAddress(address) {
		if parse, ok := parsers[strings.ToUpper(address[2:])]; ok {
			return parse(s)
		}
	}

	return nil, fmt.Errorf("%w: %q", sentence.ErrUnsupportedType, address)
}

// adapt wraps a sentence package's Parse function so that it returns an NMEASentence, and a nil
// one (not a typed nil pointer) on error.
func adapt[T sentence.NMEASentence](parse func(string) (T, error)) func(string) (sentence.NMEASentence, error) {
	return func(s string) (sentence.NMEASentence, error) {
		v, err := parse(s)
		if err != nil {
			return nil, err
		}

		return v, nil
	}
}

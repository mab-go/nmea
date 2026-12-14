// Package sentence defines what the sentence packages of this module have in common: the
// NMEASentence interface, the errors that parsers return, checksum verification, and the value
// types used by sentence fields (Optional, NMEATime, NMEADate, DataStatus, and Mode).
//
// To parse a sentence, use nmea.Parse, or the Parse function of a sentence package such as
// sentence/gga.
package sentence // import "github.com/mab-go/nmea/sentence"

// NMEASentence is implemented by every parsed sentence type, such as *gga.GGA.
type NMEASentence interface {
	// TalkerID returns the two-letter talker identifier of the sentence in upper case, e.g. "GP"
	// (GPS) or "GN" (multi-constellation GNSS). It is the first two characters of element [0].
	TalkerID() string

	// SentenceType returns the three-letter sentence formatter, e.g. "GGA". It is the last three
	// characters of element [0].
	SentenceType() string
}

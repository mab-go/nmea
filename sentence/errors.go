package sentence

import (
	"errors"
	"fmt"
)

// Sentinel errors returned (wrapped) by the parsers in this module. Test for them with [errors.Is].
//
// Every error a Parse function returns falls into exactly one of these categories:
//
//   - The sentence is not framed as "$<body>*hh" (or "!<body>*hh"): it wraps ErrMalformedSentence.
//   - The checksum does not match: it wraps ErrChecksumMismatch.
//   - nmea.Parse does not support the sentence type: it wraps ErrUnsupportedType.
//   - The sentence is of the wrong type for the parser: it is a [*ParsingError] for segment [0]
//     that wraps ErrUnexpectedType.
//   - A field is invalid or missing: it is any other [*ParsingError].
var (
	// ErrMalformedSentence indicates that the input is not framed as an NMEA sentence: it does not
	// begin with "$" (or "!"), it has no "*hh" checksum suffix, its checksum is not two hexadecimal
	// digits, its body does not start with an address field, or its body contains a byte that is
	// not printable ASCII or is a reserved "$" or "!".
	ErrMalformedSentence = errors.New("malformed sentence")

	// ErrChecksumMismatch indicates that the checksum calculated over the sentence body does not
	// match the checksum the sentence declares. The sentence was most likely corrupted in transit.
	ErrChecksumMismatch = errors.New("checksum mismatch")

	// ErrUnexpectedType indicates that a well-formed sentence is not of the type the parser
	// expected, e.g. a GLL sentence (or an encapsulation sentence, which starts with "!") passed to
	// gga.Parse. The returned error is a [*ParsingError] for segment [0] that wraps
	// ErrUnexpectedType.
	ErrUnexpectedType = errors.New("unexpected sentence type")

	// ErrUnsupportedType indicates that nmea.Parse was given a well-formed sentence of a type this
	// module does not parse, such as TXT, a proprietary ("$P...") sentence, or an encapsulation
	// ("!...") sentence such as an AIS message.
	ErrUnsupportedType = errors.New("unsupported sentence type")
)

// ParsingError describes a problem with one segment (comma-separated field) of an otherwise
// well-formed NMEA sentence. Retrieve it from a returned error with [errors.As]:
//
//	var pe *sentence.ParsingError
//	if errors.As(err, &pe) {
//		fmt.Println("bad segment:", pe.Segment)
//	}
type ParsingError struct {
	// Segment is the zero-based index of the offending segment; segment [0] is the sentence's
	// address field (talker and type, e.g. "GPGGA").
	Segment int

	// Message describes what was wrong with the segment.
	Message string

	// Err is the underlying cause, if any (e.g. [strconv.ErrRange] or [ErrUnexpectedType]). It is
	// returned by Unwrap, so [errors.Is] sees through a ParsingError to its cause.
	Err error
}

// Error returns a description of the problem, including the underlying cause (if any).
func (e *ParsingError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("sentence segment [%d] %s: %v", e.Segment, e.Message, e.Err)
	}

	return fmt.Sprintf("sentence segment [%d] %s", e.Segment, e.Message)
}

// Unwrap returns the underlying cause of the error (or nil).
func (e *ParsingError) Unwrap() error {
	return e.Err
}

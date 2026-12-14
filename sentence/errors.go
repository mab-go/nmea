package sentence

import (
	"errors"
	"fmt"
)

// Sentinel errors returned (wrapped) by this package and its sub-packages. Test for them with
// [errors.Is]; every error a Parse function returns wraps exactly one of these or is a
// [*ParsingError].
var (
	// ErrMalformedSentence indicates that the input is not framed as an NMEA sentence: it does not
	// begin with "$", it has no "*hh" checksum suffix, or the checksum is not two hexadecimal
	// digits.
	ErrMalformedSentence = errors.New("malformed sentence")

	// ErrChecksumMismatch indicates that the checksum calculated over the sentence body does not
	// match the checksum the sentence declares. The sentence was most likely corrupted in transit.
	ErrChecksumMismatch = errors.New("checksum mismatch")

	// ErrUnexpectedType indicates that a well-formed sentence is not of the type the parser
	// expected, e.g. a GPGLL sentence passed to gpgga.Parse. The returned error is a
	// [*ParsingError] for segment [0] that wraps ErrUnexpectedType.
	ErrUnexpectedType = errors.New("unexpected sentence type")
)

// ParsingError describes a problem with one segment (comma-separated field) of an otherwise
// well-formed NMEA sentence. Retrieve it from a returned error with [errors.As]:
//
//	var pe *sentence.ParsingError
//	if errors.As(err, &pe) {
//		fmt.Println("bad segment:", pe.Segment)
//	}
type ParsingError struct {
	// Segment is the zero-based index of the offending segment; segment [0] is the sentence type.
	Segment int8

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

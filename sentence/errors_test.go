package sentence

import (
	"errors"
	"strconv"
	"testing"
)

func TestParsingError_Error(t *testing.T) {
	err := &ParsingError{Segment: 3, Message: "is out of range"}
	expected := "sentence segment [3] is out of range"
	if err.Error() != expected {
		t.Errorf("expected %q but was %q", expected, err.Error())
	}
}

func TestParsingError_ErrorWithCause(t *testing.T) {
	err := &ParsingError{Segment: 7, Message: "must be parsable as an int8 but was \"200\"", Err: strconv.ErrRange}
	expected := "sentence segment [7] must be parsable as an int8 but was \"200\": value out of range"
	if err.Error() != expected {
		t.Errorf("expected %q but was %q", expected, err.Error())
	}
}

func TestParsingError_Unwrap(t *testing.T) {
	var wrapped error = &ParsingError{Segment: 0, Message: "x", Err: ErrUnexpectedType}
	if !errors.Is(wrapped, ErrUnexpectedType) {
		t.Error("errors.Is should see through a ParsingError to its cause")
	}

	var pe *ParsingError
	if !errors.As(wrapped, &pe) || pe.Segment != 0 {
		t.Errorf("errors.As should extract the *ParsingError but got %v", pe)
	}

	if (&ParsingError{}).Unwrap() != nil {
		t.Error("Unwrap should return nil when there is no cause")
	}
}

package gsa

import "github.com/mab-go/nmea/internal/enum"

// SelectionMode indicates whether the receiver selects satellites automatically ("A") or manually
// ("M"). The zero value means the field was empty.
type SelectionMode int

const (
	// AutomaticSelectionMode represents automatic satellite selection.
	AutomaticSelectionMode SelectionMode = iota + 1

	// ManualSelectionMode represents manual satellite selection.
	ManualSelectionMode
)

// FixMode indicates whether a fix is unavailable ("1"), 2D ("2"), or 3D ("3"). The zero value means
// the field was empty.
type FixMode int

const (
	// NoFixMode indicates that no fix is available. Its NMEA text is "1".
	NoFixMode FixMode = iota + 1

	// Fix2DMode indicates a 2D fix. Its NMEA text is "2".
	Fix2DMode

	// Fix3DMode indicates a 3D fix. Its NMEA text is "3".
	Fix3DMode
)

// selectionModeNames is the NMEA text of each SelectionMode, indexed by value.
var selectionModeNames = []string{"", "A", "M"}

// String returns the NMEA text of m ("A" or "M"), or "" for the zero value.
func (m SelectionMode) String() string {
	return enum.String(m, selectionModeNames, "SelectionMode")
}

// MarshalText returns the NMEA text of m, or "" for the zero value. It returns an error if m
// is not a SelectionMode.
func (m SelectionMode) MarshalText() ([]byte, error) {
	return enum.MarshalText(m, selectionModeNames, "SelectionMode")
}

// UnmarshalText sets m to the SelectionMode whose NMEA text is text (in either case), or to the zero
// value if text is empty. It returns an error, and leaves m unchanged, if text is not the text of
// a SelectionMode.
func (m *SelectionMode) UnmarshalText(text []byte) error {
	v, err := enum.UnmarshalText[SelectionMode](text, selectionModeNames, "SelectionMode")
	if err != nil {
		return err
	}

	*m = v

	return nil
}

// fixModeNames is the NMEA text of each FixMode, indexed by value.
var fixModeNames = []string{"", "1", "2", "3"}

// String returns the NMEA text of f ("1", "2" or "3"), or "" for the zero value.
func (f FixMode) String() string {
	return enum.String(f, fixModeNames, "FixMode")
}

// MarshalText returns the NMEA text of f, or "" for the zero value. It returns an error if f
// is not a FixMode.
func (f FixMode) MarshalText() ([]byte, error) {
	return enum.MarshalText(f, fixModeNames, "FixMode")
}

// UnmarshalText sets f to the FixMode whose NMEA text is text (in either case), or to the zero
// value if text is empty. It returns an error, and leaves f unchanged, if text is not the text of
// a FixMode.
func (f *FixMode) UnmarshalText(text []byte) error {
	v, err := enum.UnmarshalText[FixMode](text, fixModeNames, "FixMode")
	if err != nil {
		return err
	}

	*f = v

	return nil
}

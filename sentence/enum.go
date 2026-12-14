package sentence

import "github.com/mab-go/nmea/internal/enum"

// DataStatus indicates whether the data in a sentence (e.g. GLL or RMC) is valid. It is "A"
// (valid) or "V" (invalid). The zero value means the field was empty or absent.
type DataStatus int

const (
	// ValidDataStatus ("A") indicates valid data.
	ValidDataStatus DataStatus = iota + 1

	// InvalidDataStatus ("V") indicates invalid data, e.g. no fix.
	InvalidDataStatus
)

// Mode is the positioning system mode indicator (the "FAA mode indicator") of GLL, RMC, and VTG
// sentences, added in NMEA 2.3. The zero value means the field was empty or absent.
type Mode int

const (
	// AutonomousMode ("A") indicates an autonomous fix.
	AutonomousMode Mode = iota + 1

	// DifferentialMode ("D") indicates a differential (e.g. DGPS or SBAS) fix.
	DifferentialMode

	// EstimatedMode ("E") indicates an estimated (dead reckoning) fix.
	EstimatedMode

	// ManualInputMode ("M") indicates a manually entered position.
	ManualInputMode

	// InvalidMode ("N") indicates that the data is not valid.
	InvalidMode

	// SimulatorMode ("S") indicates simulated data.
	SimulatorMode

	// FloatRTKMode ("F") indicates a float Real Time Kinematic fix (NMEA 4.10+).
	FloatRTKMode

	// RTKMode ("R") indicates a fixed-integer Real Time Kinematic fix (NMEA 4.10+).
	RTKMode

	// PreciseMode ("P") indicates a precise fix (NMEA 4.10+).
	PreciseMode
)

// dataStatusNames is the NMEA text of each DataStatus, indexed by value.
var dataStatusNames = []string{"", "A", "V"}

// String returns the NMEA text of d ("A" or "V"), or "" for the zero value.
func (d DataStatus) String() string {
	return enum.String(d, dataStatusNames, "DataStatus")
}

// MarshalText returns the NMEA text of d, or "" for the zero value. It returns an error if d
// is not a DataStatus.
func (d DataStatus) MarshalText() ([]byte, error) {
	return enum.MarshalText(d, dataStatusNames, "DataStatus")
}

// UnmarshalText sets d to the DataStatus whose NMEA text is text (in either case), or to the zero
// value if text is empty. It returns an error, and leaves d unchanged, if text is not the text of
// a DataStatus.
func (d *DataStatus) UnmarshalText(text []byte) error {
	v, err := enum.UnmarshalText[DataStatus](text, dataStatusNames, "DataStatus")
	if err != nil {
		return err
	}

	*d = v

	return nil
}

// modeNames is the NMEA text of each Mode, indexed by value.
var modeNames = []string{"", "A", "D", "E", "M", "N", "S", "F", "R", "P"}

// String returns the NMEA text of m (e.g. "A"), or "" for the zero value.
func (m Mode) String() string {
	return enum.String(m, modeNames, "Mode")
}

// MarshalText returns the NMEA text of m, or "" for the zero value. It returns an error if m
// is not a Mode.
func (m Mode) MarshalText() ([]byte, error) {
	return enum.MarshalText(m, modeNames, "Mode")
}

// UnmarshalText sets m to the Mode whose NMEA text is text (in either case), or to the zero
// value if text is empty. It returns an error, and leaves m unchanged, if text is not the text of
// a Mode.
func (m *Mode) UnmarshalText(text []byte) error {
	v, err := enum.UnmarshalText[Mode](text, modeNames, "Mode")
	if err != nil {
		return err
	}

	*m = v

	return nil
}

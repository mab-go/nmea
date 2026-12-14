package sentence

// DataStatus indicates whether the data in a sentence (e.g. GLL or RMC) is valid. It is "A"
// (valid) or "V" (invalid). The zero value means the field was empty or absent.
type DataStatus int

const (
	// ValidDataStatus ("A") indicates valid data.
	ValidDataStatus DataStatus = iota + 1 // A

	// InvalidDataStatus ("V") indicates invalid data, e.g. no fix.
	InvalidDataStatus // V
)

// Mode is the positioning system mode indicator (the "FAA mode indicator") of GLL, RMC, and VTG
// sentences, added in NMEA 2.3. The zero value means the field was empty or absent.
type Mode int

const (
	// AutonomousMode ("A") indicates an autonomous fix.
	AutonomousMode Mode = iota + 1 // A

	// DifferentialMode ("D") indicates a differential (e.g. DGPS or SBAS) fix.
	DifferentialMode // D

	// EstimatedMode ("E") indicates an estimated (dead reckoning) fix.
	EstimatedMode // E

	// ManualInputMode ("M") indicates a manually entered position.
	ManualInputMode // M

	// InvalidMode ("N") indicates that the data is not valid.
	InvalidMode // N

	// SimulatorMode ("S") indicates simulated data.
	SimulatorMode // S

	// FloatRTKMode ("F") indicates a float Real Time Kinematic fix (NMEA 4.10+).
	FloatRTKMode // F

	// RTKMode ("R") indicates a fixed-integer Real Time Kinematic fix (NMEA 4.10+).
	RTKMode // R

	// PreciseMode ("P") indicates a precise fix (NMEA 4.10+).
	PreciseMode // P
)

//go:generate go run github.com/dmarkham/enumer@v1.7.2 -type=DataStatus,Mode -text -linecomment -transform=first-upper -output=enum_gen.go

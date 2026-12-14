package gpgll

// NorthSouth indicates the hemisphere in which a latitude value resides. It can be either
// "N" or "S".
type NorthSouth int

const (
	// North represents the northern hemisphere.
	North NorthSouth = iota + 1 // N

	// South represents the southern hemisphere.
	South // S
)

// EastWest indicates the hemisphere in which a longitude value resides. It can be either
// "E" or "W".
type EastWest int

const (
	// East represents the eastern hemisphere.
	East EastWest = iota + 1 // E

	// West represents the western hemisphere.
	West // W
)

// DataStatus represents the status of a GPS fix. It can be either "A" (valid) or
// "V" (invalid).
type DataStatus int

const (
	// ValidDataStatus represents a valid GPS fix.
	ValidDataStatus DataStatus = iota + 1 // A

	// InvalidDataStatus represents an invalid GPS fix.
	InvalidDataStatus // V
)

// Mode indicates the operating mode of a positioning system (the NMEA 2.3+ "FAA mode
// indicator"). It can be one of "A", "D", "E", "M", "N", "S", or (NMEA 4.10+) "F", "R", or "P".
type Mode int

const (
	// AutonomousMode represents an autonomous operating mode.
	AutonomousMode Mode = iota + 1 // A

	// DifferentialMode represents a differential operating mode.
	DifferentialMode // D

	// EstimatedMode represents an estimated (dead reckoning) operating mode.
	EstimatedMode // E

	// ManualInputMode represents a "manual input" operating mode.
	ManualInputMode // M

	// InvalidMode represents an invalid operating mode.
	InvalidMode // N

	// SimulatorMode represents a simulated operating mode.
	SimulatorMode // S

	// FloatRTKMode represents a float Real Time Kinematic operating mode (NMEA 4.10+).
	FloatRTKMode // F

	// RTKMode represents a fixed-integer Real Time Kinematic operating mode (NMEA 4.10+).
	RTKMode // R

	// PreciseMode represents a precise operating mode (NMEA 4.10+).
	PreciseMode // P
)

//go:generate go run github.com/dmarkham/enumer@v1.6.3 -type=NorthSouth,EastWest,DataStatus,Mode -text -linecomment -transform=first-upper -output=enum_gen.go

package gga

// FixQuality indicates the type of a fix (element [6] of a GGA sentence). The zero value means
// the field was empty.
type FixQuality int

const (
	// InvalidFixQuality represents an invalid GPS fix quality. Its value is 0.
	InvalidFixQuality FixQuality = iota + 1 // 0

	// GPSFixQuality represents a standard GPS fix quality. Its value is 1.
	GPSFixQuality // 1

	// DGPSFixQuality represents a differential GPS (DGPS) fix quality. Its value is 2.
	DGPSFixQuality // 2

	// PPSFixQuality represents a precise positioning system (PPS) fix quality. Its value is 3.
	PPSFixQuality // 3

	// RTKFixQuality represents a Real Time Kinematic fix quality. Its value is 4.
	RTKFixQuality // 4

	// FloatRTKFixQuality represents a Float Real Time Kinematic fix quality. Its value is 5.
	FloatRTKFixQuality // 5

	// EstimatedFixQuality represents an estimated (dead reckoning) fix quality. Its value is 6.
	EstimatedFixQuality // 6

	// ManualInputFixQuality represents a "manual input mode" fix quality. Its value is 7.
	ManualInputFixQuality // 7

	// SimulationFixQuality represents a "simulation mode" fix quality. Its value is 8.
	SimulationFixQuality // 8
)

//go:generate go run github.com/dmarkham/enumer@v1.7.2 -type=FixQuality -text -linecomment -transform=first-upper -output=enum_gen.go

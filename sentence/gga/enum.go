package gga

import "github.com/mab-go/nmea/internal/enum"

// FixQuality indicates the type of a fix (element [6] of a GGA sentence). The zero value means
// the field was empty.
type FixQuality int

const (
	// InvalidFixQuality represents an invalid GPS fix quality. Its NMEA text is "0".
	InvalidFixQuality FixQuality = iota + 1

	// GPSFixQuality represents a standard GPS fix quality. Its NMEA text is "1".
	GPSFixQuality

	// DGPSFixQuality represents a differential GPS (DGPS) fix quality. Its NMEA text is "2".
	DGPSFixQuality

	// PPSFixQuality represents a precise positioning system (PPS) fix quality. Its NMEA text is "3".
	PPSFixQuality

	// RTKFixQuality represents a Real Time Kinematic fix quality. Its NMEA text is "4".
	RTKFixQuality

	// FloatRTKFixQuality represents a Float Real Time Kinematic fix quality. Its NMEA text is "5".
	FloatRTKFixQuality

	// EstimatedFixQuality represents an estimated (dead reckoning) fix quality. Its NMEA text is "6".
	EstimatedFixQuality

	// ManualInputFixQuality represents a "manual input mode" fix quality. Its NMEA text is "7".
	ManualInputFixQuality

	// SimulationFixQuality represents a "simulation mode" fix quality. Its NMEA text is "8".
	SimulationFixQuality
)

// fixQualityNames is the NMEA text of each FixQuality, indexed by value.
var fixQualityNames = []string{"", "0", "1", "2", "3", "4", "5", "6", "7", "8"}

// String returns the NMEA text of q (e.g. "1"), or "" for the zero value.
func (q FixQuality) String() string {
	return enum.String(q, fixQualityNames, "FixQuality")
}

// MarshalText returns the NMEA text of q, or "" for the zero value. It returns an error if q
// is not a FixQuality.
func (q FixQuality) MarshalText() ([]byte, error) {
	return enum.MarshalText(q, fixQualityNames, "FixQuality")
}

// UnmarshalText sets q to the FixQuality whose NMEA text is text (in either case), or to the zero
// value if text is empty. It returns an error, and leaves q unchanged, if text is not the text of
// a FixQuality.
func (q *FixQuality) UnmarshalText(text []byte) error {
	v, err := enum.UnmarshalText[FixQuality](text, fixQualityNames, "FixQuality")
	if err != nil {
		return err
	}

	*q = v

	return nil
}

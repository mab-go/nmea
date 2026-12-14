package sentence

import (
	"fmt"
)

// NMEATime represents a UTC time of day as reported in an NMEA sentence, such as the time of a fix.
// The wire format is (h)hmmss[.sss]; this type unpacks it into discrete fields with no
// floating-point precision loss.
//
// Parsing guarantees 0 <= Hour <= 23, 0 <= Minute <= 59, 0 <= Second <= 59 (or 60 for a leap
// second at 23:59), and 0 <= Millisecond <= 999. Fractional digits after the third are truncated.
type NMEATime struct {
	// Hour is the hour of the day, 0 to 23.
	Hour int

	// Minute is the minute of the hour, 0 to 59.
	Minute int

	// Second is the second of the minute, 0 to 59, or 60 for a leap second at 23:59.
	Second int

	// Millisecond is the fraction of the second in milliseconds, 0 to 999.
	Millisecond int
}

// String returns the canonical wire encoding of t: two digits each for hour, minute, and second,
// a period, and exactly three fractional digits (e.g. "174800.864"). Inputs that omit the
// fractional part parse as millisecond zero, so String normalizes them to ".000".
func (t NMEATime) String() string {
	return fmt.Sprintf("%02d%02d%02d.%03d", t.Hour, t.Minute, t.Second, t.Millisecond)
}

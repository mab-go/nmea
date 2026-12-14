package sentence

import (
	"fmt"
	"time"
)

// NMEADate is a UTC date as reported in an NMEA sentence, such as element [9] of an RMC sentence.
// The wire format is ddmmyy. Parsing guarantees 1 <= Month <= 12 and that Day exists in that month
// (February 29 is always accepted, because the century is not known).
type NMEADate struct {
	// Day is the day of the month, 1 to 31.
	Day int

	// Month is the month of the year, 1 to 12.
	Month int

	// Year is the two-digit year (0 to 99) exactly as sent. See Time for how a century is chosen.
	Year int
}

// String returns the wire encoding of d, "ddmmyy".
func (d NMEADate) String() string {
	return fmt.Sprintf("%02d%02d%02d", d.Day, d.Month, d.Year)
}

// Time combines d with the time of day t into a UTC [time.Time].
//
// NMEA sends only two digits of the year, so Time interprets years 80 to 99 as 1980 to 1999 and
// years 00 to 79 as 2000 to 2079 (GPS time begins in 1980). Like [time.Date], Time normalises
// values that are out of range: a leap second (t.Second == 60) becomes the first second of the next
// minute, and February 29 of a year that is not a leap year becomes March 1.
func (d NMEADate) Time(t NMEATime) time.Time {
	year := 2000 + d.Year
	if d.Year >= 80 {
		year = 1900 + d.Year
	}

	return time.Date(
		year, time.Month(d.Month), d.Day,
		t.Hour, t.Minute, t.Second, t.Millisecond*int(time.Millisecond),
		time.UTC,
	)
}

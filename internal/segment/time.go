package segment

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/mab-go/nmea/sentence"
)

// parseNMEATime parses a raw NMEA time segment string (format: (h)hmmss[.s[s[s]]]) into an
// NMEATime without any floating-point conversion. The integer part must be 4–6 ASCII digits and
// the fractional part, if present, must be ASCII digits only (signs and other characters are
// rejected). If more than three fractional digits are present, the remainder is truncated (not
// rounded).
func parseNMEATime(s string) (sentence.NMEATime, error) {
	parts := strings.Split(s, ".")
	if len(parts) > 2 {
		return sentence.NMEATime{}, fmt.Errorf("too many decimal points")
	}

	hour, minute, second, err := parseNMEATimeIntPart(parts[0])
	if err != nil {
		return sentence.NMEATime{}, err
	}

	ms, err := parseNMEATimeFracPart(parts)
	if err != nil {
		return sentence.NMEATime{}, err
	}

	if err := validateNMEATimeFields(hour, minute, second, ms); err != nil {
		return sentence.NMEATime{}, err
	}

	return sentence.NMEATime{Hour: hour, Minute: minute, Second: second, Millisecond: ms}, nil
}

// parseNMEATimeIntPart extracts hour, minute, and second from the integer portion of an NMEA time
// string (format: (h)hmmss — exactly 4, 5, or 6 ASCII digits).
func parseNMEATimeIntPart(intPart string) (hour, minute, second int, err error) {
	if len(intPart) < 4 || len(intPart) > 6 {
		return 0, 0, 0, fmt.Errorf("integer part must be 4 to 6 digits")
	}

	secondStr := intPart[len(intPart)-2:]
	minuteStr := intPart[len(intPart)-4 : len(intPart)-2]
	hourStr := intPart[:len(intPart)-4]
	if hourStr == "" {
		hourStr = "0"
	}

	hour, err = strconv.Atoi(hourStr)
	if err != nil || !allDigits(hourStr) {
		return 0, 0, 0, fmt.Errorf("invalid hour")
	}

	minute, err = strconv.Atoi(minuteStr)
	if err != nil || !allDigits(minuteStr) {
		return 0, 0, 0, fmt.Errorf("invalid minute")
	}

	second, err = strconv.Atoi(secondStr)
	if err != nil || !allDigits(secondStr) {
		return 0, 0, 0, fmt.Errorf("invalid second")
	}

	return hour, minute, second, nil
}

// parseNMEATimeFracPart extracts milliseconds from the split parts of an NMEA time string. If no
// fractional part is present (len(parts) == 1), it returns 0. If the fractional run is longer than
// three digits, only the first three are used; the rest must still be digits but are otherwise
// ignored.
func parseNMEATimeFracPart(parts []string) (int, error) {
	if len(parts) < 2 {
		return 0, nil
	}

	fracStr := parts[1]
	if !allDigits(fracStr) {
		return 0, fmt.Errorf("invalid fractional seconds")
	}

	for len(fracStr) < 3 {
		fracStr += "0"
	}

	ms, err := strconv.Atoi(fracStr[:3])
	if err != nil {
		return 0, fmt.Errorf("invalid fractional seconds")
	}

	return ms, nil
}

// validateNMEATimeFields checks that each field is within its valid NMEA range. Second may be 60
// only for UTC 23:59 (leap second).
func validateNMEATimeFields(hour, minute, second, ms int) error {
	if hour < 0 || hour > 23 {
		return fmt.Errorf("hour %d out of range [0, 23]", hour)
	}
	if minute < 0 || minute > 59 {
		return fmt.Errorf("minute %d out of range [0, 59]", minute)
	}
	if err := validateNMEATimeSecond(hour, minute, second); err != nil {
		return err
	}
	if ms < 0 || ms > 999 {
		return fmt.Errorf("millisecond %d out of range [0, 999]", ms)
	}

	return nil
}

func validateNMEATimeSecond(hour, minute, second int) error {
	if second < 0 || second > 60 {
		return fmt.Errorf("second %d out of range [0, 60]", second)
	}
	if second == 60 && (hour != 23 || minute != 59) {
		return fmt.Errorf("second 60 is only valid at UTC 23:59 (leap second)")
	}

	return nil
}

// allDigits reports whether every byte of s is an ASCII digit. It returns true for "".
func allDigits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}

	return true
}

// daysInMonth is the number of days in each month, with February allowing for a leap year (the
// century of a two-digit year is not known, so February 29 is always accepted).
var daysInMonth = [12]int{31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

// parseNMEADate parses a raw NMEA date segment string (format: ddmmyy, exactly 6 digits).
func parseNMEADate(s string) (sentence.NMEADate, error) {
	if len(s) != 6 || !allDigits(s) {
		return sentence.NMEADate{}, errors.New("must be exactly 6 digits")
	}

	day, _ := strconv.Atoi(s[0:2])
	month, _ := strconv.Atoi(s[2:4])
	year, _ := strconv.Atoi(s[4:6])

	if month < 1 || month > 12 {
		return sentence.NMEADate{}, fmt.Errorf("month %d out of range [1, 12]", month)
	}

	if last := daysInMonth[month-1]; day < 1 || day > last {
		return sentence.NMEADate{}, fmt.Errorf("day %d out of range [1, %d]", day, last)
	}

	return sentence.NMEADate{Day: day, Month: month, Year: year}, nil
}

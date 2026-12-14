package sentence

import (
	"testing"
	"time"
)

func TestNMEADate_String(t *testing.T) {
	if s := (NMEADate{Day: 8, Month: 3, Year: 1}).String(); s != "080301" {
		t.Errorf("expected \"080301\" but got %q", s)
	}
}

func TestNMEADate_Time(t *testing.T) {
	tests := []struct {
		date     NMEADate
		time     NMEATime
		expected time.Time
	}{
		{
			date:     NMEADate{Day: 8, Month: 3, Year: 1},
			time:     NMEATime{Hour: 18, Minute: 37, Second: 29, Millisecond: 500},
			expected: time.Date(2001, time.March, 8, 18, 37, 29, 500*int(time.Millisecond), time.UTC),
		},
		{
			date:     NMEADate{Day: 6, Month: 1, Year: 80},
			expected: time.Date(1980, time.January, 6, 0, 0, 0, 0, time.UTC),
		},
		{
			date:     NMEADate{Day: 31, Month: 12, Year: 79},
			expected: time.Date(2079, time.December, 31, 0, 0, 0, 0, time.UTC),
		},
		{
			date:     NMEADate{Day: 31, Month: 12, Year: 99},
			expected: time.Date(1999, time.December, 31, 0, 0, 0, 0, time.UTC),
		},
		{ // a leap second rolls over into the next minute, as time.Date does
			date:     NMEADate{Day: 31, Month: 12, Year: 16},
			time:     NMEATime{Hour: 23, Minute: 59, Second: 60},
			expected: time.Date(2017, time.January, 1, 0, 0, 0, 0, time.UTC),
		},
		{ // February 29 of a year that is not a leap year becomes March 1
			date:     NMEADate{Day: 29, Month: 2, Year: 23},
			expected: time.Date(2023, time.March, 1, 0, 0, 0, 0, time.UTC),
		},
	}
	for _, tt := range tests {
		t.Run(tt.date.String(), func(t *testing.T) {
			if actual := tt.date.Time(tt.time); !actual.Equal(tt.expected) || actual.Location() != time.UTC {
				t.Errorf("expected %v but got %v", tt.expected, actual)
			}
		})
	}
}

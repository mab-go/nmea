package segment

import (
	"testing"

	"github.com/mab-go/nmea/sentence"
)

type nmeatimeVec struct {
	input    string
	expected sentence.NMEATime
	canon    string // expected String() output
}

var validNMEATimeInputs = []nmeatimeVec{
	{
		input:    "174800.864",
		expected: sentence.NMEATime{Hour: 17, Minute: 48, Second: 0, Millisecond: 864},
		canon:    "174800.864",
	},
	{
		input:    "161229.487",
		expected: sentence.NMEATime{Hour: 16, Minute: 12, Second: 29, Millisecond: 487},
		canon:    "161229.487",
	},
	{
		input:    "215052.603",
		expected: sentence.NMEATime{Hour: 21, Minute: 50, Second: 52, Millisecond: 603},
		canon:    "215052.603",
	},
	{
		input:    "000000.000",
		expected: sentence.NMEATime{Hour: 0, Minute: 0, Second: 0, Millisecond: 0},
		canon:    "000000.000",
	},
	{
		input:    "002454",
		expected: sentence.NMEATime{Hour: 0, Minute: 24, Second: 54, Millisecond: 0},
		canon:    "002454.000",
	},
	{
		input:    "2454",
		expected: sentence.NMEATime{Hour: 0, Minute: 24, Second: 54, Millisecond: 0},
		canon:    "002454.000",
	},
	{
		input:    "183730",
		expected: sentence.NMEATime{Hour: 18, Minute: 37, Second: 30, Millisecond: 0},
		canon:    "183730.000",
	},
	{
		input:    "30000.5",
		expected: sentence.NMEATime{Hour: 3, Minute: 0, Second: 0, Millisecond: 500},
		canon:    "030000.500",
	},
	{
		input:    "30000.05",
		expected: sentence.NMEATime{Hour: 3, Minute: 0, Second: 0, Millisecond: 50},
		canon:    "030000.050",
	},
	{
		input:    "235960.000",
		expected: sentence.NMEATime{Hour: 23, Minute: 59, Second: 60, Millisecond: 0},
		canon:    "235960.000",
	},
	{
		input:    "235959.000",
		expected: sentence.NMEATime{Hour: 23, Minute: 59, Second: 59, Millisecond: 0},
		canon:    "235959.000",
	},
	{
		input:    "174800.",
		expected: sentence.NMEATime{Hour: 17, Minute: 48, Second: 0, Millisecond: 0},
		canon:    "174800.000",
	},
	{
		input:    "174800.86499",
		expected: sentence.NMEATime{Hour: 17, Minute: 48, Second: 0, Millisecond: 864},
		canon:    "174800.864",
	},
	{
		input:    "000000.999",
		expected: sentence.NMEATime{Hour: 0, Minute: 0, Second: 0, Millisecond: 999},
		canon:    "000000.999",
	},
}

func TestParseNMEATime_validInputs(t *testing.T) {
	for _, vec := range validNMEATimeInputs {
		t.Run(vec.input, func(t *testing.T) {
			got, err := parseNMEATime(vec.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != vec.expected {
				t.Errorf("expected %+v but got %+v", vec.expected, got)
			}
		})
	}
}

func TestNMEATime_String_roundTrips(t *testing.T) {
	for _, vec := range validNMEATimeInputs {
		t.Run(vec.input, func(t *testing.T) {
			got, err := parseNMEATime(vec.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.String() != vec.canon {
				t.Errorf("String() expected %q but got %q", vec.canon, got.String())
			}
		})
	}
}

var invalidNMEATimeInputs = []string{
	"",
	"bad_FixTime",
	"174800.864.0",
	"45",
	"1748XX.864",
	"174800.XY",
	"994800.000",
	"174899.000",
	"174861.000",
	"1234567",
	"125960.000",
	"225960.000",
	"235961.000",
	" 174800.864",
	"ab4812",
	"12ab34",
	"176099.000",
	"174800.-50",
	"+15900",
	"-15900",
	"12+500",
	"1748+5",
	"174800.+50",
	"174800.123xyz",
	"174800.1234x",
}

func TestParseNMEATime_invalidInputs(t *testing.T) {
	for _, input := range invalidNMEATimeInputs {
		t.Run(input, func(t *testing.T) {
			_, err := parseNMEATime(input)
			if err == nil {
				t.Errorf("expected an error for input %q but got nil", input)
			}
		})
	}
}

func TestParseNMEATime_invalidInputs_errorMessages(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "ab4812", want: "invalid hour"},
		{input: "12ab34", want: "invalid minute"},
		{input: "176099.000", want: "minute 60 out of range [0, 59]"},
		{input: "174800.-50", want: "invalid fractional seconds"},
		{input: "+15900", want: "invalid hour"},
		{input: "1748+5", want: "invalid second"},
		{input: "174800.123xyz", want: "invalid fractional seconds"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			_, err := parseNMEATime(tt.input)
			if err == nil {
				t.Fatal("expected error")
			}
			if got := err.Error(); got != tt.want {
				t.Errorf("error %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValidateNMEATimeFields_millisecondOver999(t *testing.T) {
	err := validateNMEATimeFields(0, 0, 0, 1000)
	if err == nil {
		t.Fatal("expected error")
	}
	want := "millisecond 1000 out of range [0, 999]"
	if err.Error() != want {
		t.Errorf("error %q, want %q", err.Error(), want)
	}
}

func TestParseNMEADate(t *testing.T) {
	valid := map[string]sentence.NMEADate{
		"080301": {Day: 8, Month: 3, Year: 1},
		"311299": {Day: 31, Month: 12, Year: 99},
		"010100": {Day: 1, Month: 1, Year: 0},
		"290223": {Day: 29, Month: 2, Year: 23}, // the century is unknown, so February 29 is allowed
		"300480": {Day: 30, Month: 4, Year: 80},
	}
	for input, expected := range valid {
		t.Run(input, func(t *testing.T) {
			actual, err := parseNMEADate(input)
			if err != nil || actual != expected {
				t.Errorf("expected %+v with no error but got %+v, %v", expected, actual, err)
			}
			if actual.String() != input {
				t.Errorf("String() should round-trip to %q but was %q", input, actual.String())
			}
		})
	}

	invalid := map[string]string{
		"":        "must be exactly 6 digits",
		"08031":   "must be exactly 6 digits",
		"0803011": "must be exactly 6 digits",
		"08o301":  "must be exactly 6 digits",
		"+80301":  "must be exactly 6 digits",
		"081301":  "month 13 out of range [1, 12]",
		"080001":  "month 0 out of range [1, 12]",
		"000301":  "day 0 out of range [1, 31]",
		"320101":  "day 32 out of range [1, 31]",
		"310401":  "day 31 out of range [1, 30]",
		"300201":  "day 30 out of range [1, 29]",
	}
	for input, expected := range invalid {
		t.Run(input, func(t *testing.T) {
			_, err := parseNMEADate(input)
			if err == nil || err.Error() != expected {
				t.Errorf("expected error %q but got %v", expected, err)
			}
		})
	}
}

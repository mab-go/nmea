package sentence

import "testing"

func TestNMEATime_String(t *testing.T) {
	tests := map[string]NMEATime{
		"174800.864": {Hour: 17, Minute: 48, Second: 0, Millisecond: 864},
		"000000.000": {},
		"235960.005": {Hour: 23, Minute: 59, Second: 60, Millisecond: 5},
	}
	for expected, input := range tests {
		if actual := input.String(); actual != expected {
			t.Errorf("String() of %+v should be %q but was %q", input, expected, actual)
		}
	}
}

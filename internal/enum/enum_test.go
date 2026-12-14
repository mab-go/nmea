package enum

import "testing"

type color int

var colorNames = []string{"", "R", "G"}

func TestString(t *testing.T) {
	tests := map[color]string{0: "", 1: "R", 2: "G", 3: "color(3)", -1: "color(-1)"}
	for v, expected := range tests {
		if actual := String(v, colorNames, "color"); actual != expected {
			t.Errorf("String(%d) should be %q but was %q", v, expected, actual)
		}
	}
}

func TestMarshalText(t *testing.T) {
	for v, expected := range map[color]string{0: "", 1: "R", 2: "G"} {
		if actual, err := MarshalText(v, colorNames, "color"); err != nil || string(actual) != expected {
			t.Errorf("MarshalText(%d) should be %q but was %q, %v", v, expected, actual, err)
		}
	}

	for _, v := range []color{3, -1} {
		if actual, err := MarshalText(v, colorNames, "color"); err == nil {
			t.Errorf("MarshalText(%d) should fail but was %q", v, actual)
		}
	}
}

func TestUnmarshalText(t *testing.T) {
	for text, expected := range map[string]color{"": 0, "R": 1, "g": 2} {
		if actual, err := UnmarshalText[color]([]byte(text), colorNames, "color"); err != nil || actual != expected {
			t.Errorf("UnmarshalText(%q) should be %d but was %d, %v", text, expected, actual, err)
		}
	}

	for _, text := range []string{"B", "RR", " R", "color(1)"} {
		if actual, err := UnmarshalText[color]([]byte(text), colorNames, "color"); err == nil || actual != 0 {
			t.Errorf("UnmarshalText(%q) should fail but was %d, %v", text, actual, err)
		}
	}
}

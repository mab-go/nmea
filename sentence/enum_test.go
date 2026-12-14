package sentence

import "testing"

func TestDataStatusString(t *testing.T) {
	tests := map[string]DataStatus{"A": ValidDataStatus, "V": InvalidDataStatus, "a": ValidDataStatus}
	for input, expected := range tests {
		if actual, err := DataStatusString(input); err != nil || actual != expected {
			t.Errorf("DataStatusString(%q) should be %v but was %v, %v", input, expected, actual, err)
		}
	}

	if _, err := DataStatusString("X"); err == nil {
		t.Error("DataStatusString(\"X\") should fail")
	}
}

func TestModeString(t *testing.T) {
	tests := map[string]Mode{
		"A": AutonomousMode, "D": DifferentialMode, "E": EstimatedMode, "M": ManualInputMode, "N": InvalidMode,
		"S": SimulatorMode, "F": FloatRTKMode, "R": RTKMode, "P": PreciseMode, "r": RTKMode,
	}
	for input, expected := range tests {
		if actual, err := ModeString(input); err != nil || actual != expected {
			t.Errorf("ModeString(%q) should be %v but was %v, %v", input, expected, actual, err)
		}
	}

	if _, err := ModeString("X"); err == nil {
		t.Error("ModeString(\"X\") should fail")
	}
}

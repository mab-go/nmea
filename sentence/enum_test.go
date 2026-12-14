package sentence

import (
	"encoding/json"
	"testing"
)

func TestDataStatus_text(t *testing.T) {
	tests := map[DataStatus]string{0: "", ValidDataStatus: "A", InvalidDataStatus: "V"}
	for v, text := range tests {
		if v.String() != text {
			t.Errorf("String() of %d should be %q but was %q", int(v), text, v.String())
		}

		var u DataStatus
		if err := u.UnmarshalText([]byte(text)); err != nil || u != v {
			t.Errorf("UnmarshalText(%q) should give %d but gave %d, %v", text, int(v), int(u), err)
		}
	}
}

func TestDataStatus_errors(t *testing.T) {
	var u DataStatus
	if err := u.UnmarshalText([]byte("a")); err != nil || u != ValidDataStatus {
		t.Errorf("UnmarshalText should accept lower case, but gave %d, %v", int(u), err)
	}

	if err := u.UnmarshalText([]byte("X")); err == nil || u != ValidDataStatus {
		t.Errorf("UnmarshalText(\"X\") should fail and leave the value unchanged, but gave %d, %v", int(u), err)
	}

	if s := DataStatus(9).String(); s != "DataStatus(9)" {
		t.Errorf("String() of an invalid value should be \"DataStatus(9)\" but was %q", s)
	}

	if _, err := DataStatus(9).MarshalText(); err == nil {
		t.Error("MarshalText of an invalid value should fail")
	}
}

func TestMode_text(t *testing.T) {
	tests := map[Mode]string{
		0: "", AutonomousMode: "A", DifferentialMode: "D", EstimatedMode: "E", ManualInputMode: "M", InvalidMode: "N",
		SimulatorMode: "S", FloatRTKMode: "F", RTKMode: "R", PreciseMode: "P",
	}
	for v, text := range tests {
		b, err := v.MarshalText()
		if err != nil || string(b) != text || v.String() != text {
			t.Errorf("%d should be %q but was %q (String %q), %v", int(v), text, b, v.String(), err)
		}

		var u Mode
		if err := u.UnmarshalText([]byte(text)); err != nil || u != v {
			t.Errorf("UnmarshalText(%q) should give %d but gave %d, %v", text, int(v), int(u), err)
		}
	}

	var u Mode
	if err := u.UnmarshalText([]byte("X")); err == nil {
		t.Error("UnmarshalText(\"X\") should fail")
	}

	if _, err := Mode(-1).MarshalText(); err == nil {
		t.Error("MarshalText of an invalid value should fail")
	}
}

func TestEnums_JSON(t *testing.T) {
	type fix struct {
		Status DataStatus
		Mode   Mode
	}

	for _, in := range []fix{{ValidDataStatus, RTKMode}, {}} {
		data, err := json.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}

		var out fix
		if err := json.Unmarshal(data, &out); err != nil || out != in {
			t.Errorf("%s did not round-trip: got %+v, %v", data, out, err)
		}
	}

	if data, _ := json.Marshal(fix{}); string(data) != `{"Status":"","Mode":""}` {
		t.Errorf("absent enums should marshal as \"\" but got %s", data)
	}
}

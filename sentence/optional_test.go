package sentence

import (
	"encoding/json"
	"testing"
)

func TestOptional_String(t *testing.T) {
	tests := map[string]interface{ String() string }{
		"545.4":      Optional[float64]{V: 545.4, Valid: true},
		"0":          Optional[float64]{Valid: true},
		"":           Optional[float64]{V: 1, Valid: false},
		"174800.864": Optional[NMEATime]{V: NMEATime{Hour: 17, Minute: 48, Millisecond: 864}, Valid: true},
		"080301":     Optional[NMEADate]{V: NMEADate{Day: 8, Month: 3, Year: 1}, Valid: true},
	}
	for expected, o := range tests {
		if actual := o.String(); actual != expected {
			t.Errorf("String() of %#v should be %q but was %q", o, expected, actual)
		}
	}
}

func TestOptional_JSON(t *testing.T) {
	type fix struct {
		Altitude Optional[float64]
		Sats     Optional[int]
		Time     Optional[NMEATime]
	}

	in := fix{
		Altitude: Optional[float64]{V: 545.4, Valid: true},
		Sats:     Optional[int]{Valid: true}, // a present zero
		Time:     Optional[NMEATime]{},       // absent
	}

	data, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	expected := `{"Altitude":545.4,"Sats":0,"Time":null}`
	if string(data) != expected {
		t.Errorf("expected %s but got %s", expected, data)
	}

	var out fix
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if out != in {
		t.Errorf("round trip changed the value: %+v became %+v", in, out)
	}

	out.Time = Optional[NMEATime]{V: NMEATime{Hour: 1}, Valid: true}
	if err := json.Unmarshal([]byte(`{"Time": null }`), &out); err != nil || out.Time.Valid {
		t.Errorf("null should unmarshal as absent, got %+v, %v", out.Time, err)
	}

	if err := json.Unmarshal([]byte(`{"Sats":"x"}`), &out); err == nil {
		t.Error("a value of the wrong type should fail to unmarshal")
	}
}

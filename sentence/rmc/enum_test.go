package rmc

import "testing"

func TestNavStatus_text(t *testing.T) {
	tests := map[NavStatus]string{
		0: "", SafeNavStatus: "S", CautionNavStatus: "C", UnsafeNavStatus: "U", InvalidNavStatus: "V",
	}
	for v, text := range tests {
		var u NavStatus
		if b, err := v.MarshalText(); err != nil || string(b) != text || v.String() != text ||
			u.UnmarshalText([]byte(text)) != nil || u != v {
			t.Errorf("NavStatus %d should round-trip as %q", int(v), text)
		}
	}

	var n NavStatus
	if n.UnmarshalText([]byte("X")) == nil || NavStatus(5).String() != "NavStatus(5)" {
		t.Error("an invalid NavStatus should be rejected")
	}
}

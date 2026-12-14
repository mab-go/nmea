package gsa

import "testing"

func TestSelectionMode_text(t *testing.T) {
	tests := map[SelectionMode]string{0: "", AutomaticSelectionMode: "A", ManualSelectionMode: "M"}
	for v, text := range tests {
		var u SelectionMode
		if b, err := v.MarshalText(); err != nil || string(b) != text || v.String() != text ||
			u.UnmarshalText([]byte(text)) != nil || u != v {
			t.Errorf("SelectionMode %d should round-trip as %q", int(v), text)
		}
	}

	var s SelectionMode
	if s.UnmarshalText([]byte("X")) == nil || SelectionMode(3).String() != "SelectionMode(3)" {
		t.Error("an invalid SelectionMode should be rejected")
	}
}

func TestFixMode_text(t *testing.T) {
	tests := map[FixMode]string{0: "", NoFixMode: "1", Fix2DMode: "2", Fix3DMode: "3"}
	for v, text := range tests {
		var u FixMode
		if b, err := v.MarshalText(); err != nil || string(b) != text || v.String() != text ||
			u.UnmarshalText([]byte(text)) != nil || u != v {
			t.Errorf("FixMode %d should round-trip as %q", int(v), text)
		}
	}

	var f FixMode
	if f.UnmarshalText([]byte("4")) == nil || FixMode(4).String() != "FixMode(4)" {
		t.Error("an invalid FixMode should be rejected")
	}
}

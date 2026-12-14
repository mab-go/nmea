package sentence

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Optional holds the value of a sentence field that a receiver may leave empty. NMEA marks data
// that is not available (for example, the position before a receiver has a fix) with an empty
// field. Such a field parses as an Optional with Valid == false, which is distinct from a field
// that contains an actual zero (Valid == true, V == 0).
//
// Optional is modelled on database/sql.Null.
type Optional[T any] struct {
	// V is the value. It is the zero value of T when Valid is false.
	V T

	// Valid reports whether the field was present.
	Valid bool
}

// String returns the value formatted with [fmt.Sprint], or "" if the value is absent.
func (o Optional[T]) String() string {
	if !o.Valid {
		return ""
	}

	return fmt.Sprint(o.V)
}

// MarshalJSON encodes the value, or null if the value is absent.
func (o Optional[T]) MarshalJSON() ([]byte, error) {
	if !o.Valid {
		return []byte("null"), nil
	}

	return json.Marshal(o.V)
}

// UnmarshalJSON decodes null as an absent value and anything else as a present value of type T.
func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		*o = Optional[T]{}

		return nil
	}

	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*o = Optional[T]{V: v, Valid: true}

	return nil
}

// Package enum implements the methods of the module's enum types. Each type has a table of the
// NMEA text of its values, indexed by value: index 0 is "", the zero value, which means the field
// was empty.
package enum

import (
	"fmt"
	"strings"
)

// String returns the NMEA text of v ("" for the zero value), or "Type(v)" if v is not a value of
// the type that names describes.
func String[T ~int](v T, names []string, typeName string) string {
	if int(v) >= 0 && int(v) < len(names) {
		return names[v]
	}

	return fmt.Sprintf("%s(%d)", typeName, int(v))
}

// MarshalText returns the NMEA text of v ("" for the zero value), or an error if v is not a value
// of the type that names describes.
func MarshalText[T ~int](v T, names []string, typeName string) ([]byte, error) {
	if int(v) < 0 || int(v) >= len(names) {
		return nil, fmt.Errorf("%d is not a valid %s", int(v), typeName)
	}

	return []byte(names[v]), nil
}

// UnmarshalText returns the value whose NMEA text is text, matched case-insensitively, or the zero
// value if text is empty. It returns an error if text is not the text of any value.
//
//nolint:ireturn // T is a concrete enum type at every call site, not an interface.
func UnmarshalText[T ~int](text []byte, names []string, typeName string) (T, error) {
	if len(text) == 0 {
		return 0, nil
	}

	for i := 1; i < len(names); i++ {
		if strings.EqualFold(names[i], string(text)) {
			return T(i), nil
		}
	}

	return 0, fmt.Errorf("%q is not a %s", text, typeName)
}

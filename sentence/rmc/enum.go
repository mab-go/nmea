package rmc

import "github.com/mab-go/nmea/internal/enum"

// NavStatus is the navigational status indicator of an RMC sentence (element [13], added in NMEA
// 4.10). The zero value means the field was empty or absent.
type NavStatus int

const (
	// SafeNavStatus ("S") indicates that navigation is safe.
	SafeNavStatus NavStatus = iota + 1

	// CautionNavStatus ("C") indicates that navigation calls for caution.
	CautionNavStatus

	// UnsafeNavStatus ("U") indicates that navigation is unsafe.
	UnsafeNavStatus

	// InvalidNavStatus ("V") indicates that the navigational status is not valid (not provided).
	// Most receivers always send it.
	InvalidNavStatus
)

// navStatusNames is the NMEA text of each NavStatus, indexed by value.
var navStatusNames = []string{"", "S", "C", "U", "V"}

// String returns the NMEA text of n (e.g. "V"), or "" for the zero value.
func (n NavStatus) String() string {
	return enum.String(n, navStatusNames, "NavStatus")
}

// MarshalText returns the NMEA text of n, or "" for the zero value. It returns an error if n
// is not a NavStatus.
func (n NavStatus) MarshalText() ([]byte, error) {
	return enum.MarshalText(n, navStatusNames, "NavStatus")
}

// UnmarshalText sets n to the NavStatus whose NMEA text is text (in either case), or to the zero
// value if text is empty. It returns an error, and leaves n unchanged, if text is not the text of
// a NavStatus.
func (n *NavStatus) UnmarshalText(text []byte) error {
	v, err := enum.UnmarshalText[NavStatus](text, navStatusNames, "NavStatus")
	if err != nil {
		return err
	}

	*n = v

	return nil
}

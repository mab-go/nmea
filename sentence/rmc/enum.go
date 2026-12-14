package rmc

// NavStatus is the navigational status indicator of an RMC sentence (element [13], added in NMEA
// 4.10). The zero value means the field was empty or absent.
type NavStatus int

const (
	// SafeNavStatus ("S") indicates that navigation is safe.
	SafeNavStatus NavStatus = iota + 1 // S

	// CautionNavStatus ("C") indicates that navigation calls for caution.
	CautionNavStatus // C

	// UnsafeNavStatus ("U") indicates that navigation is unsafe.
	UnsafeNavStatus // U

	// InvalidNavStatus ("V") indicates that the navigational status is not valid (not provided).
	// Most receivers always send it.
	InvalidNavStatus // V
)

//go:generate go run github.com/dmarkham/enumer@v1.7.2 -type=NavStatus -text -linecomment -transform=first-upper -output=enum_gen.go

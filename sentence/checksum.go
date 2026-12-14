package sentence

import (
	"fmt"
	"strconv"
	"strings"
)

// --- Public ------------------------------------------------------------------

// VerifyChecksum verifies the framing and checksum of the given NMEA sentence. Trailing line
// terminator characters (any mix of "\r" and "\n"), as read from a serial port or log file, are
// ignored.
//
// It returns nil if the sentence is valid. It returns an error wrapping [ErrMalformedSentence] if
// the sentence is not framed as "$<body>*hh" (or "!<body>*hh", the framing of encapsulation
// sentences such as AIS messages), if <body> does not start with an address field (it is empty or
// starts with ","), or if <body> contains a byte that is not printable ASCII or is a reserved
// delimiter ("$" or "!", e.g. from two sentences run together). It returns an error wrapping
// [ErrChecksumMismatch] if the checksum calculated over <body> differs from hh. Hexadecimal digits
// in hh may be upper- or lowercase.
func VerifyChecksum(sentence string) error {
	_, err := verifyChecksum(sentence)

	return err
}

// --- Private -----------------------------------------------------------------

// trimTerminator removes any trailing CR/LF characters from s.
func trimTerminator(s string) string {
	return strings.TrimRight(s, "\r\n")
}

// verifyChecksum implements VerifyChecksum. On success it also returns the sentence body: the text
// between the start delimiter and "*", with any line terminator removed.
func verifyChecksum(sentence string) (string, error) {
	body, declared, err := splitSentence(trimTerminator(sentence))
	if err != nil {
		return "", err
	}

	calculated, err := checksumBody(body)
	if err != nil {
		return "", err
	}

	if calculated != declared {
		return "", fmt.Errorf(
			"%w: calculated checksum value \"%02X\" does not match sentence-specified value of \"%02X\"",
			ErrChecksumMismatch,
			calculated,
			declared,
		)
	}

	return body, nil
}

// splitSentence splits s, which must be framed as "$<body>*hh" or "!<body>*hh", into its body and
// the value of its two-digit hexadecimal checksum hh. The body must start with an address field.
func splitSentence(s string) (string, byte, error) {
	if s == "" {
		return "", 0, fmt.Errorf("%w: sentence is empty", ErrMalformedSentence)
	}

	if s[0] != '$' && s[0] != '!' {
		return "", 0, fmt.Errorf("%w: character [0] must be \"$\" or \"!\" but was %q", ErrMalformedSentence, s[:1])
	}

	star := strings.IndexByte(s, '*')
	if star < 0 {
		return "", 0, fmt.Errorf("%w: sentence does not contain a checksum", ErrMalformedSentence)
	}

	hh := s[star+1:]
	if len(hh) != 2 {
		return "", 0, fmt.Errorf(
			"%w: there must be exactly 2 characters after \"*\" but there were %d",
			ErrMalformedSentence,
			len(hh),
		)
	}

	declared, err := strconv.ParseUint(hh, 16, 8)
	if err != nil {
		return "", 0, fmt.Errorf("%w: checksum %q is not a 2-digit hexadecimal number", ErrMalformedSentence, hh)
	}

	if star == 1 || s[1] == ',' {
		return "", 0, fmt.Errorf("%w: sentence has no address field", ErrMalformedSentence)
	}

	return s[1:star], byte(declared), nil
}

// checksumBody returns the XOR of every byte of body. It returns an error if body contains a byte
// that is not printable ASCII or is a reserved start delimiter ("$" or "!"); the latter usually
// means two sentences ran together on a noisy line.
func checksumBody(body string) (byte, error) {
	var calculated byte
	for i := range len(body) {
		c := body[i]
		if c < 0x20 || c > 0x7E || c == '$' || c == '!' {
			return 0, fmt.Errorf("%w: invalid character %q at position %d", ErrMalformedSentence, body[i:i+1], i+1)
		}

		calculated ^= c
	}

	return calculated, nil
}

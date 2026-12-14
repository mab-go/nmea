package sentence

import (
	"fmt"
	"strconv"
	"strings"
)

// --- Public ------------------------------------------------------------------

// VerifyChecksum verifies the framing and checksum of the given NMEA sentence. A trailing line
// terminator ("\r\n" or "\n"), as read from a serial port or log file, is ignored.
//
// It returns nil if the sentence is valid, an error wrapping [ErrMalformedSentence] if the sentence
// is not framed as "$<body>*hh", or an error wrapping [ErrChecksumMismatch] if the checksum
// calculated over <body> differs from hh. Hexadecimal digits in hh may be upper- or lowercase.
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
// between "$" and "*", with any line terminator removed.
func verifyChecksum(sentence string) (string, error) {
	s := trimTerminator(sentence)

	if s == "" {
		return "", fmt.Errorf("%w: sentence is empty", ErrMalformedSentence)
	}

	if s[0] != '$' {
		return "", fmt.Errorf("%w: character [0] must be \"$\" but was %q", ErrMalformedSentence, s[:1])
	}

	star := strings.IndexByte(s, '*')
	if star < 0 {
		return "", fmt.Errorf("%w: sentence does not contain a checksum", ErrMalformedSentence)
	}

	declared := s[star+1:]
	if len(declared) != 2 {
		return "", fmt.Errorf(
			"%w: there must be exactly 2 characters after \"*\" but there were %d",
			ErrMalformedSentence,
			len(declared),
		)
	}

	declaredVal, err := strconv.ParseUint(declared, 16, 8)
	if err != nil {
		return "", fmt.Errorf("%w: checksum %q is not a 2-digit hexadecimal number", ErrMalformedSentence, declared)
	}

	body := s[1:star]

	var calculated byte
	for i := range len(body) {
		calculated ^= body[i]
	}

	if calculated != byte(declaredVal) {
		return "", fmt.Errorf(
			"%w: calculated checksum value \"%02X\" does not match sentence-specified value of \"%s\"",
			ErrChecksumMismatch,
			calculated,
			strings.ToUpper(declared),
		)
	}

	return body, nil
}

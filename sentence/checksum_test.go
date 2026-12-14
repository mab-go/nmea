package sentence

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestVerifyChecksum_goodData(t *testing.T) {
	for _, d := range goodFixtures {
		t.Run(d.title, func(t *testing.T) {
			if err := VerifyChecksum(d.sentence); err != nil {
				t.Errorf("checksum verification failed: %v", err)
			}
		})
	}
}

func TestVerifyChecksum_invalidChecksums(t *testing.T) {
	for _, d := range badChecksumFixtures {
		t.Run(d.title, func(t *testing.T) {
			err := VerifyChecksum(d.sentence)
			if err == nil {
				t.Fatal("checksum verification succeeded (but should not have)")
			}

			expectedMsg := fmt.Sprintf(
				"checksum mismatch: calculated checksum value \"%s\" does not match sentence-specified value of \"%s\"",
				d.actualChecksum,
				d.advertisedChecksum)
			if err.Error() != expectedMsg {
				t.Errorf("error message should have been '%v' but was '%v'", expectedMsg, err.Error())
			}
		})
	}
}

func TestVerifyChecksum_malformedData(t *testing.T) {
	for _, d := range malformedFixtures {
		t.Run(d.title, func(t *testing.T) {
			err := VerifyChecksum(d.sentence)
			if err == nil {
				t.Fatal("checksum verification succeeded (but should not have)")
			}

			if err.Error() != d.errMsg {
				t.Errorf("error message should have been '%v' but was '%v'", d.errMsg, err.Error())
			}
		})
	}
}

func ExampleVerifyChecksum_validSentence() {
	err := VerifyChecksum("$GPGGA,174800.864,4002.741,N,07618.550,W,1,12,1.0,0.0,M,0.0,M,,*70")
	fmt.Printf("err == %v", err)
	// Output:
	// err == <nil>
}

func ExampleVerifyChecksum_invalidSentence() {
	err := VerifyChecksum("$GPGGA,174800.864,4002.741,N,07618.550,W,1,12,1.0,0.0,M,0.0,M,,*24")
	fmt.Printf("err == %v", err)
	// Output:
	// err == checksum mismatch: calculated checksum value "70" does not match sentence-specified value of "24"
}

func TestVerifyChecksum_errorKinds(t *testing.T) {
	tests := map[string]struct {
		input string
		want  error // nil means the sentence is valid
	}{
		"Valid":                  {input: "$GPGLL,4916.45,N,12311.12,W,225444,A*31"},
		"Valid, Lowercase Hex":   {input: "$GPGGA,002454,3553.5295,N,13938.6570,E,1,05,2.2,18.3,M,39.0,M,,*7f"},
		"Valid, CRLF Terminated": {input: "$GPGLL,4916.45,N,12311.12,W,225444,A*31\r\n"},
		"Valid, LF Terminated":   {input: "$GPGLL,4916.45,N,12311.12,W,225444,A*31\n"},
		"Valid, Encapsulation":   {input: "!AIVDM,1,1,,A,13aEOK?P00PD2wVMdLDRhgvL289?,0*26"},
		"Valid, Any Terminators": {input: "$GPGLL,4916.45,N,12311.12,W,225444,A*31\n\r\n"},
		"Empty Body":             {input: "$*00", want: ErrMalformedSentence},
		"Empty Address":          {input: "$,A*2D", want: ErrMalformedSentence},
		"Empty":                  {input: "", want: ErrMalformedSentence},
		"Only Terminator":        {input: "\r\n", want: ErrMalformedSentence},
		"Only Start Delimiter":   {input: "$", want: ErrMalformedSentence},
		"Non-Hex Checksum":       {input: "$GPGLL,4916.45,N,12311.12,W,225444,A*ZZ", want: ErrMalformedSentence},
		"Signed Checksum":        {input: "$GPGLL,4916.45,N,12311.12,W,225444,A*+1", want: ErrMalformedSentence},
		"Two Checksums":          {input: "$GPGLL,4916.45,N,12311.12,W,225444,A*31*31", want: ErrMalformedSentence},
		"Trailing Space":         {input: "$GPGLL,4916.45,N,12311.12,W,225444,A*31 ", want: ErrMalformedSentence},
		"Mismatch":               {input: "$GPGLL,4916.45,N,12311.12,W,225444,A*32", want: ErrChecksumMismatch},
		// Bytes outside printable ASCII and reserved delimiters are rejected even when the
		// (byte-wise) checksum matches; "$" or "!" in the body usually means two sentences ran
		// together on a noisy line.
		"Non-ASCII Byte":          {input: "$\xe9*E9", want: ErrMalformedSentence},
		"NUL Byte":                {input: "$A\x00B*03", want: ErrMalformedSentence},
		"Tab":                     {input: "$A\tB*0A", want: ErrMalformedSentence},
		"Embedded CR":             {input: "$A\rB*0E", want: ErrMalformedSentence},
		"Start Delimiter in Body": {input: "$GPGSA,A,3,03,22,,,,,,,,,,,1.8,0.8,1.6,$!*1E", want: ErrMalformedSentence},
		"Bang in Body":            {input: "$A!B*22", want: ErrMalformedSentence},
		"Hex Escape Allowed":      {input: "$A^2CB*2C"},
	}
	for title, tt := range tests {
		t.Run(title, func(t *testing.T) {
			err := VerifyChecksum(tt.input)
			if tt.want == nil {
				if err != nil {
					t.Errorf("expected no error but got %v", err)
				}

				return
			}
			if !errors.Is(err, tt.want) {
				t.Errorf("errors.Is(%v, %v) should have been true", err, tt.want)
			}
		})
	}
}

func TestVerifyChecksum_nonHexMessage(t *testing.T) {
	err := VerifyChecksum("$GPGLL,4916.45,N,12311.12,W,225444,A*ZZ")
	expected := "malformed sentence: checksum \"ZZ\" is not a 2-digit hexadecimal number"
	if err == nil || err.Error() != expected {
		t.Errorf("error should have been %q but was %v", expected, err)
	}
}

func TestVerifyChecksum_invalidCharacterMessage(t *testing.T) {
	err := VerifyChecksum("$A\xc3B*C0")
	if expected := "malformed sentence: invalid character \"\\xc3\" at position 2"; err == nil || err.Error() != expected {
		t.Errorf("error should have been %q but was %v", expected, err)
	}

	err = VerifyChecksum("$GPGGA,1$GPGLL,2*21")
	expected := "malformed sentence: invalid character \"$\" at position 8"
	if err == nil || err.Error() != expected {
		t.Errorf("error should have been %q but was %v", expected, err)
	}
}

// framedSentence matches a sentence that VerifyChecksum must accept as framed: "$" or "!", a body
// of printable ASCII other than "$", "!" and "*" that does not start with ",", then "*" and two
// hexadecimal digits.
var framedSentence = regexp.MustCompile(
	`^[$!]([\x20\x22\x23\x25-\x29\x2B\x2D-\x7E][\x20\x22\x23\x25-\x29\x2B-\x7E]*)\*([0-9A-Fa-f]{2})$`)

// expectedChecksumError is an independent model of VerifyChecksum: it returns the sentinel error
// that VerifyChecksum(s) should wrap, or nil if s is valid.
func expectedChecksumError(s string) error {
	m := framedSentence.FindStringSubmatch(strings.TrimRight(s, "\r\n"))
	if m == nil {
		return ErrMalformedSentence
	}

	var sum byte
	for i := range len(m[1]) {
		sum ^= m[1][i]
	}

	if fmt.Sprintf("%02X", sum) != strings.ToUpper(m[2]) {
		return ErrChecksumMismatch
	}

	return nil
}

func FuzzVerifyChecksum(f *testing.F) {
	for _, fixtures := range [][]fixture{goodFixtures, badChecksumFixtures, malformedFixtures} {
		for _, fx := range fixtures {
			f.Add(fx.sentence)
		}
	}

	f.Fuzz(func(t *testing.T, s string) {
		err := VerifyChecksum(s)

		wantErr := expectedChecksumError(s)

		switch {
		case wantErr == nil && err != nil:
			t.Fatalf("VerifyChecksum(%q) should succeed but returned %v", s, err)
		case wantErr != nil && !errors.Is(err, wantErr):
			t.Fatalf("VerifyChecksum(%q) should return an error wrapping %v but returned %v", s, wantErr, err)
		case errors.Is(err, ErrMalformedSentence) && errors.Is(err, ErrChecksumMismatch):
			t.Fatalf("VerifyChecksum(%q) returned an error in two categories: %v", s, err)
		}
	})
}

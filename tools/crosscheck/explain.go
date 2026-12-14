package main

import (
	"math"
	"strconv"
	"strings"
)

// explain returns the ID of the rule in KNOWN_DIFFERENCES.md that explains d, a difference found
// in text, a sentence of type sentenceType, or "" if no rule does. Keep the rules narrow: each must
// match only the difference its entry in KNOWN_DIFFERENCES.md describes.
func explain(sentenceType, text string, d diff) string {
	fields := segments(text)

	switch sentenceType {
	case "GGA":
		return explainGGA(fields, d)
	case "GSA":
		return explainGSA(fields, d)
	case "GSV":
		return explainGSV(d)
	case "RMC":
		return explainRMC(fields, d)
	}

	return ""
}

// explainGGA implements explain for GGA sentences.
func explainGGA(fields []string, d diff) string {
	// KD1: go-nmea rejects the GGA fix qualities 7 (manual input) and 8 (simulator) of NMEA 2.3.
	if d.field == "(parse)" && d.mine == "ok" &&
		(strings.HasSuffix(d.theirs, "invalid fix quality: 7") || strings.HasSuffix(d.theirs, "invalid fix quality: 8")) {
		return "KD1"
	}

	// KD6: go-nmea rejects a GGA sentence without element [14] (the DGPS station ID).
	if len(fields) == 14 && d.field == "(parse)" && d.mine == "ok" &&
		strings.HasSuffix(d.theirs, "invalid dgps id: index out of range") {
		return "KD6"
	}

	return ""
}

// longGSAFields are the GSA fields that go-nmea misreads when a sentence has more than 12 PRN
// slots (KD4).
var longGSAFields = map[string]bool{"PRNs": true, "PDOP": true, "HDOP": true, "VDOP": true}

// explainGSA implements explain for GSA sentences.
func explainGSA(fields []string, d diff) string {
	// KD4: go-nmea reads only the first 12 PRN slots of a GSA sentence with more than 12, and its
	// DOPs from the slots that follow.
	if len(fields) > 19 && longGSAFields[d.field] {
		return "KD4"
	}

	// KD7: go-nmea rejects a GSA sentence whose element [18] is a decimal number (SiRF TriG).
	if len(fields) == 19 && strings.Contains(fields[18], ".") && d.field == "(parse)" && d.mine == "ok" &&
		strings.Contains(d.theirs, "invalid system ID") {
		return "KD7"
	}

	return ""
}

// explainGSV implements explain for GSV sentences.
func explainGSV(d diff) string {
	// KD2: go-nmea accepts a GSV sentence whose satellite fields do not form whole blocks.
	if d.field == "(parse)" && d.theirs == "ok" && strings.Contains(d.mine, "must start a satellite block of 4 segments") {
		return "KD2"
	}

	// KD8: go-nmea keeps a satellite block without an ID (as ID 0); mab-go/nmea skips it.
	mine, err1 := strconv.Unquote(d.mine)
	theirs, err2 := strconv.Unquote(d.theirs)

	if d.field == "Satellites" && err1 == nil && err2 == nil && mine != theirs && mine == withoutZeroIDs(theirs) {
		return "KD8"
	}

	return ""
}

// explainRMC implements explain for RMC sentences.
func explainRMC(fields []string, d diff) string {
	// KD3: mab-go/nmea reads a magnetic variation above 180 degrees (e.g. 999.9) as absent.
	if v, err := strconv.ParseFloat(d.theirs, 64); err == nil && d.field == "MagneticVariation" &&
		d.mine == "absent" && math.Abs(v) > 180 {
		return "KD3"
	}

	// KD5: go-nmea rejects an RMC sentence with a single magnetic variation element followed by
	// the mode, which it reads as the direction.
	if len(fields) == 12 && d.field == "(parse)" && d.mine == "ok" &&
		d.theirs == "error: nmea: "+fields[0]+" invalid direction: "+fields[11] {
		return "KD5"
	}

	return ""
}

// segments returns the comma-separated segments of text, a sentence framed as "$<body>*hh", or nil
// if text is not framed that way.
func segments(text string) []string {
	star := strings.LastIndexByte(text, '*')
	if len(text) < 2 || text[0] != '$' || star < 1 {
		return nil
	}

	return strings.Split(text[1:star], ",")
}

// withoutZeroIDs returns sats, a list of satellites formatted as "id/elevation/azimuth/snr"
// separated by spaces, without those whose ID is 0.
func withoutZeroIDs(sats string) string {
	var kept []string

	for _, s := range strings.Fields(sats) {
		if !strings.HasPrefix(s, "0/") {
			kept = append(kept, s)
		}
	}

	return strings.Join(kept, " ")
}

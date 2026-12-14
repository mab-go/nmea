package main

import "strings"

// explain returns the ID of the rule in KNOWN_DIFFERENCES.md that explains d, a difference found
// in a sentence of type sentenceType, or "" if no rule does. Keep the rules narrow: each must match
// only the difference its entry in KNOWN_DIFFERENCES.md describes.
func explain(sentenceType string, d diff) string {
	// KD1: go-nmea rejects the GGA fix qualities 7 (manual input) and 8 (simulator) of NMEA 2.3.
	if sentenceType == "GGA" && d.field == "(parse)" && d.mine == "ok" &&
		(strings.HasSuffix(d.theirs, "invalid fix quality: 7") || strings.HasSuffix(d.theirs, "invalid fix quality: 8")) {
		return "KD1"
	}

	// KD2: go-nmea accepts a GSV sentence whose satellite fields do not form whole blocks.
	if sentenceType == "GSV" && d.field == "(parse)" && d.theirs == "ok" &&
		strings.Contains(d.mine, "must start a satellite block of 4 segments") {
		return "KD2"
	}

	return ""
}

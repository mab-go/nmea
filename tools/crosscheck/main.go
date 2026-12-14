// Command crosscheck parses every "$" line of the corpus in testdata/corpus with both
// github.com/mab-go/nmea and github.com/adrianmo/go-nmea, and compares the results field by field.
//
// It reports each difference, and exits with status 1 if any difference is not explained by a rule
// in KNOWN_DIFFERENCES.md (see explain). Run it from this directory with "go run ." or from the
// repository root with "make crosscheck".
//
// It lives in its own module so that the library itself has no dependencies.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	gonmea "github.com/adrianmo/go-nmea"
	"github.com/mab-go/nmea"
	"github.com/mab-go/nmea/sentence"
	"github.com/mab-go/nmea/sentence/gga"
	"github.com/mab-go/nmea/sentence/gll"
	"github.com/mab-go/nmea/sentence/gsa"
)

// coordinateTolerance is the largest difference, in degrees, allowed between the libraries'
// latitudes or longitudes. They convert ddmm.mmmm differently, so the last bits may differ.
const coordinateTolerance = 1e-7

// comparers compare a sentence parsed by both libraries, by sentence type.
var comparers = map[string]func(mine sentence.NMEASentence, theirs gonmea.Sentence) []diff{
	"GGA": compareGGA,
	"GLL": compareGLL,
	"GSA": compareGSA,
	"GSV": compareGSV,
	"RMC": compareRMC,
	"VTG": compareVTG,
}

// diff is a difference between the libraries' results for one field (or, for field "(parse)",
// for whether the sentence parses at all).
type diff struct {
	field        string
	mine, theirs string
}

// line is one "$" line of a corpus log.
type line struct {
	pos  string // "file:line"
	text string
}

func main() {
	corpus := flag.String("corpus", "../../testdata/corpus", "the corpus directory")
	verbose := flag.Bool("v", false, "also print the differences that KNOWN_DIFFERENCES.md explains")
	flag.Parse()

	lines, err := readCorpus(*corpus)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	if unexplained := run(lines, *verbose); unexplained > 0 {
		fmt.Printf("FAIL: %d unexplained differences\n", unexplained)
		os.Exit(1)
	}

	fmt.Println("ok: no unexplained differences")
}

// run compares the libraries over lines, prints a report, and returns the number of unexplained
// differences.
func run(lines []line, verbose bool) int {
	compared := map[string]int{}
	explained := map[string]int{}
	unexplained := 0

	for _, l := range lines {
		sentenceType, diffs := compareLine(l.text)
		if sentenceType == "" {
			continue
		}

		compared[sentenceType]++

		for _, d := range diffs {
			id := explain(sentenceType, d)
			if id == "" {
				unexplained++
			} else {
				explained[id]++
			}

			if id == "" || verbose {
				fmt.Printf("%s: %s %s: mab-go/nmea %s, go-nmea %s [%s]\n\t%s\n", l.pos, sentenceType, d.field, d.mine,
					d.theirs, orDefault(id, "UNEXPLAINED"), l.text)
			}
		}
	}

	return unexplained + report(compared, explained)
}

// report prints how many lines of each type were compared and how many differences each rule
// explained. It returns the number of types in comparers with no lines compared, which is an error.
func report(compared, explained map[string]int) int {
	for _, sentenceType := range sortedKeys(compared) {
		fmt.Printf("%s: %d lines compared\n", sentenceType, compared[sentenceType])
	}

	for _, id := range sortedKeys(explained) {
		fmt.Printf("%s: %d differences\n", id, explained[id])
	}

	missing := 0

	for sentenceType := range comparers {
		if compared[sentenceType] == 0 {
			fmt.Printf("no %s lines were compared\n", sentenceType)
			missing++
		}
	}

	return missing
}

// compareLine parses s with both libraries. It returns "" if s is not of a type in comparers;
// otherwise it returns the sentence type and the differences between the results.
func compareLine(s string) (string, []diff) {
	mine, myErr := nmea.Parse(s)
	theirs, theirErr := gonmea.Parse(strings.TrimRight(s, "\r\n"))

	sentenceType := ""

	switch {
	case myErr == nil:
		sentenceType = mine.SentenceType()
	case theirErr == nil && !errors.Is(myErr, sentence.ErrUnsupportedType):
		sentenceType = theirs.DataType()
	}

	compare := comparers[sentenceType]
	if compare == nil {
		return "", nil
	}

	switch {
	case myErr != nil && theirErr != nil:
		return sentenceType, nil
	case myErr != nil:
		return sentenceType, []diff{{field: "(parse)", mine: "error: " + myErr.Error(), theirs: "ok"}}
	case theirErr != nil:
		return sentenceType, []diff{{field: "(parse)", mine: "ok", theirs: "error: " + theirErr.Error()}}
	}

	c := &comparison{}
	c.text("Talker", mine.TalkerID(), theirs.TalkerID())
	c.text("SentenceType", mine.SentenceType(), theirs.DataType())

	return sentenceType, append(c.diffs, compare(mine, theirs)...)
}

func compareGGA(mine sentence.NMEASentence, theirs gonmea.Sentence) []diff {
	m, t := mine.(*gga.GGA), theirs.(gonmea.GGA)
	c := &comparison{}
	c.time("FixTime", m.FixTime, t.Time)
	c.float("Latitude", m.Latitude, t.Latitude, coordinateTolerance)
	c.float("Longitude", m.Longitude, t.Longitude, coordinateTolerance)
	c.text("FixQuality", enumText(int(m.FixQuality), m.FixQuality.String()), t.FixQuality)
	c.int("SatCount", m.SatCount, t.NumSatellites)
	c.float("HDOP", m.HDOP, t.HDOP, 0)
	c.float("Altitude", m.Altitude, t.Altitude, 0)
	c.float("GeoidHeight", m.GeoidHeight, t.Separation, 0)
	c.floatText("DGPSUpdateAge", m.DGPSUpdateAge, t.DGPSAge)
	c.intText("DGPSStationID", m.DGPSStationID, t.DGPSId)

	return c.diffs
}

func compareGLL(mine sentence.NMEASentence, theirs gonmea.Sentence) []diff {
	m, t := mine.(*gll.GLL), theirs.(gonmea.GLL)
	c := &comparison{}
	c.float("Latitude", m.Latitude, t.Latitude, coordinateTolerance)
	c.float("Longitude", m.Longitude, t.Longitude, coordinateTolerance)
	c.time("FixTime", m.FixTime, t.Time)
	c.text("DataStatus", enumText(int(m.DataStatus), m.DataStatus.String()), t.Validity)
	c.text("Mode", enumText(int(m.Mode), m.Mode.String()), t.FFAMode)

	return c.diffs
}

func compareGSA(mine sentence.NMEASentence, theirs gonmea.Sentence) []diff {
	m, t := mine.(*gsa.GSA), theirs.(gonmea.GSA)
	c := &comparison{}
	c.text("SelectionMode", enumText(int(m.SelectionMode), m.SelectionMode.String()), t.Mode)
	c.text("FixMode", enumText(int(m.FixMode), m.FixMode.String()), t.FixType)

	theirPRNs := make([]string, 0, len(t.SV))
	for _, sv := range t.SV {
		theirPRNs = append(theirPRNs, strings.TrimLeft(sv, "0"))
	}

	myPRNs := make([]string, 0, len(m.PRNs))
	for _, id := range m.PRNs {
		myPRNs = append(myPRNs, strconv.Itoa(id))
	}

	c.text("PRNs", strings.Join(myPRNs, " "), strings.Join(theirPRNs, " "))
	c.float("PDOP", m.PDOP, t.PDOP, 0)
	c.float("HDOP", m.HDOP, t.HDOP, 0)
	c.float("VDOP", m.VDOP, t.VDOP, 0)
	c.int("SystemID", m.SystemID, t.SystemID)

	return c.diffs
}

// comparison collects the differences between two results. go-nmea has no notion of an absent
// value, so an absent value here matches go-nmea's zero value (0, "", or an invalid Time).
type comparison struct {
	diffs []diff
}

func (c *comparison) add(field string, mine, theirs any) {
	c.diffs = append(c.diffs, diff{field: field, mine: fmt.Sprintf("%v", mine), theirs: fmt.Sprintf("%v", theirs)})
}

func (c *comparison) text(field, mine, theirs string) {
	if mine != theirs {
		c.add(field, strconv.Quote(mine), strconv.Quote(theirs))
	}
}

func (c *comparison) float(field string, mine sentence.Optional[float64], theirs, tolerance float64) {
	switch {
	case !mine.Valid && theirs != 0:
		c.add(field, "absent", theirs)
	case mine.Valid && math.Abs(mine.V-theirs) > tolerance:
		c.add(field, mine.V, theirs)
	}
}

func (c *comparison) int(field string, mine sentence.Optional[int], theirs int64) {
	if (!mine.Valid && theirs != 0) || (mine.Valid && int64(mine.V) != theirs) {
		c.add(field, mine, theirs)
	}
}

// floatText compares a number with go-nmea's unparsed text for it.
func (c *comparison) floatText(field string, mine sentence.Optional[float64], theirs string) {
	v, err := strconv.ParseFloat(theirs, 64)
	if mine.Valid != (theirs != "") || (mine.Valid && (err != nil || v != mine.V)) {
		c.add(field, mine, strconv.Quote(theirs))
	}
}

// intText compares an integer with go-nmea's unparsed text for it.
func (c *comparison) intText(field string, mine sentence.Optional[int], theirs string) {
	v, err := strconv.Atoi(theirs)
	if mine.Valid != (theirs != "") || (mine.Valid && (err != nil || v != mine.V)) {
		c.add(field, mine, strconv.Quote(theirs))
	}
}

func (c *comparison) time(field string, mine sentence.Optional[sentence.NMEATime], theirs gonmea.Time) {
	t := sentence.NMEATime{Hour: theirs.Hour, Minute: theirs.Minute, Second: theirs.Second,
		Millisecond: theirs.Millisecond}
	if mine.Valid != theirs.Valid || (mine.Valid && mine.V != t) {
		c.add(field, mine, theirs)
	}
}

// enumText returns s, the text of an enum value v, or "" if v is the zero value (an empty field).
func enumText(v int, s string) string {
	if v == 0 {
		return ""
	}

	return s
}

// readCorpus returns every line starting with "$" of every log in the subdirectories of dir.
func readCorpus(dir string) ([]line, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*", "*.log"))
	if err != nil || len(files) == 0 {
		return nil, fmt.Errorf("no corpus logs found in %s: %w", dir, err)
	}

	var lines []line

	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}

		rel, _ := filepath.Rel(dir, path)
		for i, text := range bytes.Split(data, []byte("\n")) {
			if bytes.HasPrefix(text, []byte("$")) {
				lines = append(lines, line{pos: fmt.Sprintf("%s:%d", filepath.ToSlash(rel), i+1), text: string(text)})
			}
		}
	}

	return lines, nil
}

func sortedKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	return keys
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}

	return s
}

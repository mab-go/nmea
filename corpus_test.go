package nmea_test

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/mab-go/nmea"
	"github.com/mab-go/nmea/internal/nmeatest"
	"github.com/mab-go/nmea/sentence"
)

// corpusDir holds real receiver logs; see its README.md for their sources and license.
const corpusDir = "testdata/corpus"

// corpusTypes are the sentence types nmea.Parse supports. Every corpus line of one of these types
// must parse unless it is listed in expected-failures.txt.
var corpusTypes = map[string]bool{"GGA": true, "GLL": true, "GSA": true, "GSV": true, "RMC": true, "VTG": true}

// minCorpusFiles is the number of different logs (receivers) each supported type must come from.
const minCorpusFiles = 2

// corpusLine is one "$" line of a corpus log.
type corpusLine struct {
	file string // relative to corpusDir, with "/" separators
	line int    // 1-based
	text string
}

func (l corpusLine) key() string {
	return fmt.Sprintf("%s:%d", l.file, l.line)
}

// formatter returns the sentence formatter (e.g. "GGA") of a line that has a talker-style address,
// and "" for any other line (including proprietary "$P" sentences).
func (l corpusLine) formatter() string {
	address, _, _ := strings.Cut(l.text[1:], ",")
	address, _, _ = strings.Cut(address, "*")

	if len(address) != 5 || address[0] == 'P' || address[0] == 'p' {
		return ""
	}

	return strings.ToUpper(address[2:])
}

// expectedFailure is an entry of expected-failures.txt.
type expectedFailure struct {
	category nmeatest.Category
	reason   string
	used     bool
}

// readCorpus returns every line of every log in corpusDir that starts with "$".
func readCorpus(t *testing.T) []corpusLine {
	t.Helper()

	files, err := filepath.Glob(filepath.Join(corpusDir, "*", "*.log"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no corpus logs found in %s: %v", corpusDir, err)
	}

	var lines []corpusLine

	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}

		rel, _ := filepath.Rel(corpusDir, path)
		for i, text := range bytes.Split(data, []byte("\n")) {
			if bytes.HasPrefix(text, []byte("$")) {
				lines = append(lines, corpusLine{file: filepath.ToSlash(rel), line: i + 1, text: string(text)})
			}
		}
	}

	return lines
}

// readExpectedFailures parses expected-failures.txt: one "file:line category reason" entry per
// line, with "#" comments and blank lines ignored.
func readExpectedFailures(t *testing.T) map[string]*expectedFailure {
	t.Helper()

	f, err := os.Open(filepath.Join(corpusDir, "expected-failures.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	valid := map[nmeatest.Category]bool{
		nmeatest.Malformed: true, nmeatest.Checksum: true, nmeatest.Unsupported: true, nmeatest.WrongType: true,
		nmeatest.Field: true,
	}
	entries := map[string]*expectedFailure{}
	scanner := bufio.NewScanner(f)

	for n := 1; scanner.Scan(); n++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}

		fields := strings.SplitN(text, " ", 3)
		if len(fields) != 3 || !valid[nmeatest.Category(fields[1])] || strings.TrimSpace(fields[2]) == "" {
			t.Fatalf("expected-failures.txt:%d: want \"file:line category reason\", got %q", n, text)
		}

		if entries[fields[0]] != nil {
			t.Fatalf("expected-failures.txt:%d: duplicate entry for %s", n, fields[0])
		}

		entries[fields[0]] = &expectedFailure{category: nmeatest.Category(fields[1]), reason: fields[2]}
	}

	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}

	return entries
}

// TestCorpus parses every "$" line of the real receiver logs in testdata/corpus. Lines of a
// supported type must parse, and other lines must be reported as unsupported, except for the lines
// listed (with the category of their error) in expected-failures.txt.
func TestCorpus(t *testing.T) {
	expected := readExpectedFailures(t)
	stats := &corpusStats{parsed: map[string]int{}, files: map[string]map[string]bool{},
		failed: map[nmeatest.Category]int{}}

	for _, l := range readCorpus(t) {
		result, err := nmea.Parse(l.text)
		stats.record(l, result, err)

		if msg := checkCorpusLine(l, err, expected[l.key()]); msg != "" {
			t.Errorf("%s: %s\n\t%s", l.key(), msg, l.text)
		}
	}

	for key, entry := range expected {
		if !entry.used {
			t.Errorf("expected-failures.txt lists %s, which is not a \"$\" line of the corpus", key)
		}
	}

	stats.check(t)
}

// checkCorpusLine returns a description of what is wrong with err, the result of parsing l, or ""
// if it is what the corpus rules expect. entry is l's entry in expected-failures.txt, if any; it is
// marked as used.
func checkCorpusLine(l corpusLine, err error, entry *expectedFailure) string {
	category, ok := nmeatest.Classify(err)

	switch {
	case err != nil && !ok:
		return fmt.Sprintf("error %q breaks the error contract", err)
	case entry != nil:
		entry.used = true

		if err == nil {
			return fmt.Sprintf("listed in expected-failures.txt as %q but now parses; remove the entry", entry.category)
		}

		if category != entry.category {
			return fmt.Sprintf("listed as %q but failed as %q: %v", entry.category, category, err)
		}
	case corpusTypes[l.formatter()] && err != nil:
		return err.Error()
	case !corpusTypes[l.formatter()] && category != nmeatest.Unsupported:
		return fmt.Sprintf("expected an unsupported-type error but got %v", err)
	}

	return ""
}

// corpusStats counts the outcomes of parsing the corpus.
type corpusStats struct {
	parsed map[string]int             // sentence type -> lines parsed
	files  map[string]map[string]bool // sentence type -> logs with a parsed line
	failed map[nmeatest.Category]int  // error category -> lines
}

func (s *corpusStats) record(l corpusLine, result sentence.NMEASentence, err error) {
	if err != nil {
		category, _ := nmeatest.Classify(err)
		s.failed[category]++

		return
	}

	sentenceType := result.SentenceType()
	s.parsed[sentenceType]++

	if s.files[sentenceType] == nil {
		s.files[sentenceType] = map[string]bool{}
	}

	s.files[sentenceType][l.file] = true
}

// check logs the counts, and fails t unless every supported type was parsed from at least
// minCorpusFiles logs.
func (s *corpusStats) check(t *testing.T) {
	t.Helper()

	types := make([]string, 0, len(corpusTypes))
	for sentenceType := range corpusTypes {
		types = append(types, sentenceType)
	}

	sort.Strings(types)

	for _, sentenceType := range types {
		n := len(s.files[sentenceType])
		t.Logf("%s: %d lines parsed from %d logs", sentenceType, s.parsed[sentenceType], n)

		if n < minCorpusFiles {
			t.Errorf("%s lines parsed from only %d logs; the corpus needs at least %d", sentenceType, n, minCorpusFiles)
		}
	}

	t.Logf("errors by category: %v", s.failed)
}

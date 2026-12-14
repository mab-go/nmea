package nmea_test

import (
	"os"
	"strings"
	"testing"
)

// between returns the text of s after the first occurrence of start and before the next
// occurrence of end, or fails t.
func between(t *testing.T, s, start, end string) string {
	t.Helper()

	_, after, ok := strings.Cut(s, start)
	if !ok {
		t.Fatalf("%q not found", start)
	}

	text, _, ok := strings.Cut(after, end)
	if !ok {
		t.Fatalf("%q not found after %q", end, start)
	}

	return text
}

// TestReadme checks that the README's Quick Start is the body of ExampleParse, which go test
// compiles and runs, and that it shows the example's output.
func TestReadme(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}

	source, err := os.ReadFile("nmea_test.go")
	if err != nil {
		t.Fatal(err)
	}

	quickStart := between(t, string(readme), "func main() {\n", "\n}\n```")
	example := between(t, string(source), "func ExampleParse() {\n", "\n\t// Output:\n")

	if quickStart != example {
		t.Errorf("the README Quick Start differs from ExampleParse in nmea_test.go:\n%s\n---\n%s", quickStart, example)
	}

	printed := between(t, string(readme), "This prints:\n\n```\n", "\n```")
	output := between(t, string(source), "\t// Output:\n", "\n}")

	lines := strings.Split(output, "\n")
	want := make([]string, 0, len(lines))

	for _, line := range lines {
		want = append(want, strings.TrimPrefix(strings.TrimSpace(line), "// "))
	}

	if printed != strings.Join(want, "\n") {
		t.Errorf("the README's output differs from ExampleParse's:\n%s\n---\n%s", printed, strings.Join(want, "\n"))
	}
}

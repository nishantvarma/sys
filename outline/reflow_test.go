package outline

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// The canonical note is testdata/ragged, refilled testdata/filled; the
// canonical program testdata/program, refilled testdata/program-filled.

// none is what Reflow says on lines that hold no prose.
const none = "nothing here to refill"

// lines is the file's lines, as ed holds them.
func lines(t *testing.T, file string) []string {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

// alike is whether two readings say the same: each part's kind, words,
// tags, runs and parts, whatever line it starts on.
func alike(a, b []*Node) bool {
	same := func(x, y *Node) bool {
		words := slices.Equal(strings.Fields(x.Text),
			strings.Fields(y.Text))
		return x.Kind == y.Kind && words &&
			slices.Equal(x.Tags, y.Tags) &&
			alike(x.Runs, y.Runs) && alike(x.Kids, y.Kids)
	}
	return slices.EqualFunc(a, b, same)
}

// joined is lines as one text, to say in a failure.
func joined(ls []string) string { return strings.Join(ls, "\n") }

// TestReflow: the canonical note, refilled whole, is testdata/filled.
func TestReflow(t *testing.T) {
	ragged := lines(t, "testdata/ragged")
	filled := lines(t, "testdata/filled")
	lo, hi, out, err := Reflow("note", ragged, 0, len(ragged)-1)
	got := slices.Concat(ragged[:lo], out, ragged[hi:])
	if !slices.Equal(got, filled) || err != nil {
		t.Errorf("refilled, %v:\n%s\nwant testdata/filled:\n%s", err,
			joined(got), joined(filled))
	}
}

// TestReflowSame: refilled, the note reads the same, refills to itself, fits.
func TestReflowSame(t *testing.T) {
	ragged := lines(t, "testdata/ragged")
	filled := lines(t, "testdata/filled")
	read := func(ls []string) []*Node {
		ps, _ := Parts(strings.NewReader(strings.Join(ls, "\n")), "")
		return ps
	}
	if !alike(read(ragged), read(filled)) {
		t.Error("testdata/filled reads otherwise than testdata/ragged")
	}
	lo, hi, out, err := Reflow("note", filled, 0, len(filled)-1)
	if lo != hi || len(out) > 0 || err != nil {
		t.Errorf("refilled again: lines %d to %d, %q, %v", lo, hi, out,
			err)
	}
	for i, l := range filled {
		if width(l) > Measure && !slices.Contains(ragged, l) {
			t.Errorf("line %d, %d wide, past the measure", i+1,
				width(l))
		}
	}
}

// TestReflowTouched: Reflow refills only the prose the lines touch.
func TestReflowTouched(t *testing.T) {
	ragged := lines(t, "testdata/ragged")
	filled := lines(t, "testdata/filled")
	for _, c := range []struct {
		from, to int // the lines touched
		lo, hi   int // the lines of ragged it refills
		in, out  int // the lines of filled they become
		err      string
	}{
		{5, 5, 4, 7, 3, 6, ""},       // in the first paragraph
		{8, 10, 8, 12, 7, 10, ""},    // across the item and the step
		{0, 0, 0, 0, 0, 0, none},     // the note's head
		{22, 22, 22, 22, 0, 0, none}, // a head of #s
		{3, 3, 3, 3, 0, 0, none},     // a blank line
		{18, 18, 18, 18, 0, 0, none}, // the paragraph over the table
		{30, 30, 30, 30, 0, 0, none}, // the code
		{35, 35, 35, 35, 0, 0, none}, // markdown's table, padded
	} {
		lo, hi, out, err := Reflow("note", ragged, c.from, c.to)
		want := filled[c.in:c.out]
		if lo != c.lo || hi != c.hi || !slices.Equal(out, want) ||
			why(err) != c.err {
			t.Errorf("%d to %d: %d %d %q %q, want %d %d %q %q",
				c.from, c.to, lo, hi, out, why(err),
				c.lo, c.hi, want, c.err)
		}
	}
}

// TestReflowProgram: in Go only a comment is prose, refilled caret by caret.
func TestReflowProgram(t *testing.T) {
	program := lines(t, "testdata/program")
	filled := lines(t, "testdata/program-filled")
	got := program
	for _, c := range []struct {
		at      int // the caret's line
		lo, hi  int // the lines it refills
		in, out int // the lines of filled they become
		err     string
	}{
		{9, 9, 9, 0, 0, none},    // code
		{6, 6, 6, 0, 0, none},    // the code block in the doc
		{13, 13, 13, 0, 0, none}, // a comment after code
		{10, 10, 13, 9, 11, ""},  // the comment in code
		{2, 2, 5, 2, 4, ""},      // the doc's first paragraph
	} {
		lo, hi, out, err := Reflow("p.go", got, c.at, c.at)
		want := filled[c.in:c.out]
		if lo != c.lo || hi != c.hi || !slices.Equal(out, want) ||
			why(err) != c.err {
			t.Errorf("line %d: %d %d %q %q, want %d %d %q %q",
				c.at, lo, hi, out, why(err),
				c.lo, c.hi, want, c.err)
		}
		got = slices.Concat(got[:lo], out, got[hi:])
	}
	if !slices.Equal(got, filled) {
		t.Errorf("refilled:\n%s\nwant testdata/program-filled:\n%s",
			joined(got), joined(filled))
	}
	read := func(ls []string) []*Node {
		ps, _ := Go(strings.NewReader(strings.Join(ls, "\n")), "p.go")
		return ps
	}
	if !alike(read(program), read(filled)) {
		t.Error("Go reads testdata/program-filled otherwise")
	}
}

// TestReflowScript: a script's comment is prose behind #, but not its example.
func TestReflowScript(t *testing.T) {
	script := []string{
		"#!/usr/bin/env rc",
		"# o opens what cur names,",
		"# a file or a folder; for example,",
		"#",
		"#   o sys/README.md",
		"o $*",
	}
	for _, c := range []struct {
		at     int // the caret's line
		lo, hi int // the lines it refills
		out    []string
		err    string
	}{
		{0, 0, 0, nil, none}, // the #! line
		{4, 4, 4, nil, none}, // the example
		{1, 1, 3, []string{"# o opens what cur names, a file or a" +
			" folder; for example,"}, ""},
	} {
		lo, hi, out, err := Reflow("o", script, c.at, c.at)
		if lo != c.lo || hi != c.hi || !slices.Equal(out, c.out) ||
			why(err) != c.err {
			t.Errorf("line %d: %d %d %q %q, want %d %d %q %q",
				c.at, lo, hi, out, why(err),
				c.lo, c.hi, c.out, c.err)
		}
	}
}

// TestFill: first fit, no line starting as a mark, a wide word alone.
func TestFill(t *testing.T) {
	for _, c := range []struct {
		text, head, hang string
		right            int
		want             string
	}{
		{"an item, whose text hangs under its mark", "- ", "  ", 16,
			"- an item, whose|  text hangs|  under its mark"},
		{"a sign in a sum, as in x - y", "", "", 12,
			"a sign in a|sum, as in|x - y"},
		{"head # stays", "", "", 4, "head #|stays"},
		{"code ``` stays", "", "", 4, "code ```|stays"},
		{"keeps a reference whole", "", "", 7,
			"keeps a|reference|whole"},
	} {
		ls := fill(words(c.text), c.head, c.hang, c.right)
		if got := strings.Join(ls, "|"); got != c.want {
			t.Errorf("%q to %d: %q, want %q", c.text, c.right, got,
				c.want)
		}
	}
}

// TestWords: an address in backticks is one word, a lone backtick a letter.
func TestWords(t *testing.T) {
	for _, c := range []struct{ text, want string }{
		{"cites `design/view:/Kinds, never looks/` whole",
			"cites|`design/view:/Kinds, never looks/`|whole"},
		{"`view/term.go` and `design/view:/Kinds, never/`, cited",
			"`view/term.go`|and|`design/view:/Kinds, never/`,|" +
				"cited"},
		{"a ` with no pair is a letter",
			"a|`|with|no|pair|is|a|letter"},
	} {
		if got := strings.Join(words(c.text), "|"); got != c.want {
			t.Errorf("%q: %q, want %q", c.text, got, c.want)
		}
	}
}

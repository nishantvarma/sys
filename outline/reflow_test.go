package outline

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// The canonical note is testdata/ragged: written by hand, and wrapped
// unevenly by an edit since, it holds once each thing a note's prose may
// be: a head past the measure, a lead indented under it, a paragraph, an
// item and a step whose text hangs under its mark, an item numbered, its
// text hung past its number, a row whose text hangs at its column, a
// paragraph with a table directly under it, a head of #s and a paragraph
// under it that cites an address, a paragraph with a sign in its words,
// and a code.
// testdata/filled is what Reflow makes of it, and diff shows what moved.
// The canonical program, testdata/program, is a Go file, its prose its
// comments: a doc comment, a code block in it, and a comment nested in
// code; testdata/program-filled is it, its comments refilled.

// script is the canonical script, an rc file: its #! line, a comment with
// an example indented in it, a blank line of it before, and code.
var script = []string{
	"#!/usr/bin/env rc",
	"# o opens what cur names,",
	"# a file or a folder; for example,",
	"#",
	"#   o sys/README.md",
	"o $*",
}

// lines is the file's lines, as ed holds them.
func lines(t *testing.T, file string) []string {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

// reflowed is ls with what Reflow answers for from to to in its place, and
// the error.
func reflowed(name string, ls []string, from, to int) ([]string, error) {
	lo, hi, out, err := Reflow(name, ls, from, to)
	return slices.Concat(ls[:lo], out, ls[hi:]), err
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

// TestReflow: Reflow refills the canonical note, whole, into
// testdata/filled: the lead, each paragraph, item, step and row filled
// first fit to the measure, its text hung where its reader hangs it; the
// heads, past the measure or not, the code and the blank lines as
// written; the paragraph over the table as written too, for its reader
// places the table by its last line; the address whole, on the next line
// when it does not fit, though its first word would; and the sign in the
// sum off a line's start, where its reader would read a bullet.
func TestReflow(t *testing.T) {
	ragged := lines(t, "testdata/ragged")
	filled := lines(t, "testdata/filled")
	got, err := reflowed("note", ragged, 0, len(ragged)-1)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, filled) {
		t.Errorf("refilled:\n%s\nwant testdata/filled:\n%s",
			joined(got), joined(filled))
	}
}

// TestReflowSame: the canonical note reads the same refilled: Parts reads
// the same parts in testdata/filled, their words the same; Reflow on it
// says it is filled already; and no line it made is past the measure.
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

// TestReflowTouched: Reflow refills only the prose the lines touch, and
// answers with just the lines it changed: a caret in the canonical note's
// first paragraph refills it alone, and lines across the item and the step
// refill those two; a caret on a head, the note's or one of #s, on a blank
// line, on the paragraph over the table or on the code refills nothing,
// and says there is nothing there to refill.
func TestReflowTouched(t *testing.T) {
	ragged := lines(t, "testdata/ragged")
	filled := lines(t, "testdata/filled")
	for _, c := range []struct {
		from, to int // the lines touched
		lo, hi   int // the lines of ragged it refills
		in, out  int // the lines of filled they become
	}{
		{5, 5, 4, 7, 3, 6},    // a caret in the first paragraph
		{8, 10, 8, 12, 7, 10}, // lines across the item and the step
	} {
		lo, hi, out, err := Reflow("note", ragged, c.from, c.to)
		if lo != c.lo || hi != c.hi || err != nil ||
			!slices.Equal(out, filled[c.in:c.out]) {
			t.Errorf("lines %d to %d: lines %d to %d, %v:\n%s",
				c.from+1, c.to+1, lo+1, hi, err, joined(out))
		}
	}
	for _, at := range []int{0, 22, 3, 18, 30} {
		if _, err := reflowed("note", ragged, at, at); err == nil {
			t.Errorf("line %d, %q: refilled, nothing to though",
				at+1, ragged[at])
		}
	}
}

// TestReflowProgram: in a program only a comment is prose, a note behind
// its mark. In the canonical program a caret in the comment nested in code
// fills it to the line's limit, short of the measure, for its indent and
// its mark take room; and one in the doc comment refills its first
// paragraph behind //, the code block and the paragraph past it as
// written: testdata/program-filled, which Go reads the same, declarations
// and docs. A caret on code, on the code block, or on a line with a
// comment after code, says there is nothing there to refill. A script's
// comment is a note behind #, the example indented in it code, and its #!
// line no comment.
func TestReflowProgram(t *testing.T) {
	program := lines(t, "testdata/program")
	filled := lines(t, "testdata/program-filled")
	got, err := reflowed("p.go", program, 10, 10)
	if err == nil {
		got, err = reflowed("p.go", got, 2, 2)
	}
	if err != nil || !slices.Equal(got, filled) {
		t.Errorf("refilled, %v:\n%s\nwant its -filled:\n%s", err,
			joined(got), joined(filled))
	}
	read := func(ls []string) []*Node {
		ps, _ := Go(strings.NewReader(strings.Join(ls, "\n")), "p.go")
		return ps
	}
	if !alike(read(program), read(filled)) {
		t.Error("Go reads testdata/program-filled otherwise")
	}
	for _, at := range []int{9, 6, 13} {
		if _, err := reflowed("p.go", program, at, at); err == nil {
			t.Errorf("line %d, %q: refilled, nothing to though",
				at+1, program[at])
		}
	}
	got, err = reflowed("o", script, 1, 1)
	want := slices.Concat(script[:1],
		[]string{"# o opens what cur names, a file or a folder; for" +
			" example,"}, script[3:])
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("the script's comment, %v:\n%s", err, joined(got))
	}
	for _, at := range []int{0, 4} {
		if _, err := reflowed("o", script, at, at); err == nil {
			t.Errorf("line %d, %q: refilled, nothing to though",
				at+1, script[at])
		}
	}
}

// TestFill: first fit, as nroff fills, at a measure small enough to see:
// the first line after its head and the rest after its hang, each ending
// before the word that would take it past the measure. A word that would
// start a line as a mark, a bullet, a head or a fence, goes down with the
// word before it, or, the first on its line, stays past the measure; and
// so does a word wider than the measure.
func TestFill(t *testing.T) {
	for _, c := range []struct {
		text, head, hang string
		right            int
		want             string
	}{
		{"one two three four", "- ", "  ", 9,
			"- one two|  three|  four"},
		{"a sum of 1 - 2 is", "", "", 10, "a sum of|1 - 2 is"},
		{"a # b", "", "", 2, "a #|b"},
		{"a ```x y", "", "", 3, "a ```x|y"},
		{"a measure-wide b", "", "", 5, "a|measure-wide|b"},
	} {
		ls := fill(words(c.text), c.head, c.hang, c.right)
		if got := strings.Join(ls, "|"); got != c.want {
			t.Errorf("%q to %d: %q, want %q", c.text, c.right, got,
				c.want)
		}
	}
}

// TestWords: a text's words, but an address, what is between a pair of
// backticks, one word, spaces and all; a backtick with no pair is a letter
// like any other.
func TestWords(t *testing.T) {
	for _, c := range []struct{ text, want string }{
		{"cites `rule/general/reference:/an address/` whole",
			"cites|`rule/general/reference:/an address/`|whole"},
		{"`a` and `b c`, two", "`a`|and|`b c`,|two"},
		{"a ` with no pair", "a|`|with|no|pair"},
	} {
		if got := strings.Join(words(c.text), "|"); got != c.want {
			t.Errorf("%q: %q, want %q", c.text, got, c.want)
		}
	}
}

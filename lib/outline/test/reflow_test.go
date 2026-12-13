package outline

import (
	"slices"
	"strings"
	"testing"
)

// The canonical note is testdata/ragged, which refills to testdata/filled;
// the canonical program is testdata/program, which refills to
// testdata/program-filled.

// none is what Reflow says on lines that hold no prose.
const none = "nothing here to refill"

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

// The canonical note, refilled whole, is testdata/filled.
func TestReflow(t *testing.T) {
	ragged := rows(t, "ragged")
	filled := rows(t, "filled")
	lo, hi, out, err := Reflow("note", ragged, 0, len(ragged)-1)
	got := slices.Concat(ragged[:lo], out, ragged[hi:])
	if !slices.Equal(got, filled) || err != nil {
		t.Errorf("refilled, %v:\n%s\nwant testdata/filled:\n%s", err,
			lines(got...), lines(filled...))
	}
}

// The note refilled reads the same, refills to itself, fits.
func TestReflowSame(t *testing.T) {
	ragged := rows(t, "ragged")
	filled := rows(t, "filled")
	read := func(ls []string) []*Node {
		ps, _ := Parts(strings.NewReader(lines(ls...)), "")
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

// refilled is what Reflow does to a file, its text touched where a line starts
// with >: a - before each line it takes out, a + before each it puts there,
// or why it does neither.
func refilled(name, marked string) string {
	ls := strings.Split(strings.TrimSuffix(marked, "\n"), "\n")
	from, to := len(ls), 0
	for i, l := range ls {
		if l, ok := strings.CutPrefix(l, "> "); ok {
			ls[i], from, to = l, min(from, i), i
		}
	}
	lo, hi, out, err := Reflow(name, ls, from, to)
	if err != nil {
		return err.Error()
	}
	s := ""
	for _, l := range ls[lo:hi] {
		s += text("- " + l)
	}
	for _, l := range out {
		s += text("+ " + l)
	}
	return s
}

// Reflow refills the prose touched, and no other.
func TestReflowTouched(t *testing.T) {
	for _, c := range []struct{ name, in, want string }{
		// a paragraph, from any line of it
		{"note", text("a view", "draws", "", "a key", "> asks"),
			text("- a key", "- asks", "+ a key asks")},
		// each part the lines are across
		{"note", text("1. a view", ">    draws",
			"> 2. a key", "   asks"),
			text("- 1. a view", "-    draws",
				"- 2. a key", "-    asks",
				"+ 1. a view draws", "+ 2. a key asks")},
		// what is filled already stays
		{"note", text("> a view draws"), ""},
		// a head, a blank line, code and a table are no prose
		{"note", text("> # a view", "draws"), none},
		{"note", text("a view", "> ", "draws"), none},
		{"note", text("```", "> a view", "draws", "```"), none},
		{"note", text("> | a view |", "|--------|"), none},
		// a paragraph over a block keeps its breaks, which place it
		{"note", text("> a view", "draws", "  key  a rune"), none},
		// in a program only a comment is prose, its mark on each line
		{"view.go", text("\t// a view", "> \t// draws", "\tx := 1"),
			text("- \t// a view", "- \t// draws",
				"+ \t// a view draws")},
		// but not one after code, nor its own code
		{"view.go", text("> x := 1 // a view", "// draws"), none},
		{"view.go", text("// a view", "//", "> //\tdraws"), none},
		// in a script, what a # leads, but for the #! and an example
		{"o", text("#!/bin/rc", "> # a view", "# draws"),
			text("- # a view", "- # draws", "+ # a view draws")},
		{"o", text("> #!/bin/rc", "# a view"), none},
		{"o", text("#!/bin/rc", "# a view, as", "#", "> #   o view"),
			none},
	} {
		if got := refilled(c.name, c.in); got != c.want {
			t.Errorf("%s, %q:\n%s\nwant:\n%s", c.name, c.in, got,
				c.want)
		}
	}
}

// The canonical program, refilled from its last line up, is
// testdata/program-filled, and reads the same.
func TestReflowProgram(t *testing.T) {
	program := rows(t, "program")
	filled := rows(t, "program-filled")
	got := program
	for at := len(got) - 1; at >= 0; at-- {
		lo, hi, out, err := Reflow("program.go", got, at, at)
		if err == nil {
			got = slices.Concat(got[:lo], out, got[hi:])
		}
	}
	if !slices.Equal(got, filled) {
		t.Errorf("refilled:\n%s\nwant testdata/program-filled:\n%s",
			lines(got...), lines(filled...))
	}
	read := func(ls []string) []*Node {
		ps, _ := Go(strings.NewReader(lines(ls...)), "program.go")
		return ps
	}
	if !alike(read(program), read(filled)) {
		t.Error("Go reads testdata/program-filled otherwise")
	}
}

// First fit, no line starting as a mark, a wide word alone.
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

// An address in backticks is one word, a lone backtick a letter.
func TestWords(t *testing.T) {
	for _, c := range []struct{ text, want string }{
		{"cites `doc/design/view.md:/Kinds, never looks/` whole",
			"cites|`doc/design/view.md:/Kinds, never looks/`|" +
				"whole"},
		{"`lib/view/view.go` and " +
			"`doc/design/view.md:/Kinds, never/`, cited",
			"`lib/view/view.go`|and|" +
				"`doc/design/view.md:/Kinds, never/`,|cited"},
		{"a ` with no pair is a letter",
			"a|`|with|no|pair|is|a|letter"},
	} {
		if got := strings.Join(words(c.text), "|"); got != c.want {
			t.Errorf("%q: %q, want %q", c.text, got, c.want)
		}
	}
}

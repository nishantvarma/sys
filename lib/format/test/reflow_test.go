package format_test

import (
	"bufio"
	"os"
	"slices"
	"testing"

	"sys/lib/format"
)

// lines are a file's lines.
func lines(t *testing.T, file string) []string {
	t.Helper()
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var ls []string
	for s := bufio.NewScanner(f); s.Scan(); {
		ls = append(ls, s.Text())
	}
	return ls
}

// reflow is a file's lines after = on lines from to to, counted from 0.
func reflow(name string, ls []string, from, to int) []string {
	lo, hi, out, _ := format.Reflow(name, ls, from, to)
	return slices.Concat(ls[:lo], out, ls[hi:])
}

// After = on each of its lines, a file of testdata/ragged is the one of its
// name in testdata/filled, which = leaves as it is.
func TestReflow(t *testing.T) {
	for _, name := range []string{"note", "note.md", "view.go",
		"view.sh"} {
		want := lines(t, "testdata/filled/"+name)
		for _, from := range []string{"ragged", "filled"} {
			got := lines(t, "testdata/"+from+"/"+name)
			for at := len(got) - 1; at >= 0; at-- {
				got = reflow(name, got, at, at)
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s/%s is now %s", from, name,
					text(got...))
			}
		}
	}
}

// = fills the paragraphs it is said on, and no other.
func TestReflowTouched(t *testing.T) {
	note := []string{"a view", "draws", "", "a key", "asks"}
	for _, c := range []struct {
		from, to int
		want     []string
	}{
		{0, 0, []string{"a view draws", "", "a key", "asks"}},
		{4, 4, []string{"a view", "draws", "", "a key asks"}},
		{1, 3, []string{"a view draws", "", "a key asks"}},
		{2, 2, note},
	} {
		got := reflow("note", note, c.from, c.to)
		if !slices.Equal(got, c.want) {
			t.Errorf("lines %d to %d: %q, want %q", c.from, c.to,
				got, c.want)
		}
	}
}

// A paragraph of a no-break space alone has no word to fill, and stays.
func TestReflowBare(t *testing.T) {
	view := []string{"package view", "", "// \u00a0", "func Draw() {}"}
	if got := reflow("view.go", view, 2, 2); !slices.Equal(got, view) {
		t.Errorf("%q, want %q", got, view)
	}
}

// Where there is no prose = says so.
func TestReflowNone(t *testing.T) {
	for _, line := range []string{"", "# a head", "```"} {
		_, _, out, err := format.Reflow("note", []string{line}, 0, 0)
		if err == nil {
			t.Errorf("%q is now %q", line, out)
		}
	}
}

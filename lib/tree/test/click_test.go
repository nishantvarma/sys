package tree

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// clicked is what a click on the rune after the | of line names, in the file
// at path with sel selected.
func clicked(path, line, sel string) string {
	before, after, _ := strings.Cut(line, "|")
	ln := &Node{Text: before + after}
	if a, b, ok := strings.Cut(ln.Text, sel); ok && sel != "" {
		ln.Runs = []*Node{{Text: a}, {Text: sel, Sel: true}, {Text: b}}
	}
	return Clicked(&Node{ID: path, Kids: []*Node{ln}}, 0,
		utf8.RuneCountInString(before)+1)
}

// A click in ./design/mouse names a file, or else its word.
func TestClicked(t *testing.T) {
	root := folder(t, map[string]string{"sh/o": "", "design/mouse": "",
		"design/eye": "", "design/@eye": ""})
	for _, c := range []struct{ line, want string }{
		// a word that names no file is itself, and a blank is none
		{"→ git l|og -p", "log"},
		{"→ git| log -p", ""},
		// a word that names a file is the file, at its line
		{"as e|ye:3 says", "./design/eye:3"},
		// what is around the name is stripped
		{"as (e|ye), says", "./design/eye"},
		// a path is looked up in each folder above too
		{"as sh|/o says", "./sh/o"},
		// a bare name is not, nor an absolute path
		{"as s|h says", "sh"},
		{"as /sh|/o says", "/sh/o"},
		// a pair of backticks holds one name, blanks and all, and
		// the text that c finds its line by
		{"as `./eye:/a v|iew/` says", "./design/eye:/a view/"},
		// and a name that is a file's is not stripped
		{"as `@e|ye` says", "./design/@eye"},
		// what is between two pairs is no name
		{"`sh/o` eye: s|ays `sh/o`", "says"},
		// a link names where it points, and what is past it does not
		{"as [t|he shell](../sh/o) says", "./sh/o"},
		{"as [the shell](../sh/o) s|ays", "says"},
	} {
		got := clicked(root+"/design/mouse", c.line, "")
		got = strings.Replace(got, root, ".", 1)
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.line, got, c.want)
		}
	}
}

// A click past a line's end or below the last names nothing.
func TestClickedPast(t *testing.T) {
	text := &Node{Kids: []*Node{{Text: "git log -p"}}}
	for _, c := range []struct{ line, at int }{{0, 99}, {1, 1}} {
		if got := Clicked(text, c.line, c.at); got != "" {
			t.Errorf("line %d at %d: %q, want none", c.line, c.at,
				got)
		}
	}
}

// A click in the selection, git log here, names it whole, and one beside it
// what is there.
func TestClickedSelection(t *testing.T) {
	for _, c := range []struct{ line, want string }{
		{"|as git log says", "as"},
		{"as |git log says", "git log"},
		{"as git lo|g says", "git log"},
		{"as git log| says", ""},
	} {
		got := clicked("/design/mouse", c.line, "git log")
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.line, got, c.want)
		}
	}
}

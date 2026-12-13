package main

import (
	"os"
	"slices"
	"testing"

	"sys/lib/state"
)

// fm's end ends the frame, unless ed holds work; another pane's end moves
// the eye on.
func TestFace(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	unsaved := state.Path("unsaved", "none")
	for _, c := range []struct {
		ends, unsaved string
		eye           string // the pane with the eye, before
		want          string
	}{
		{"ed", "", "ed", "the eye on fm"},
		{"ed", "", "fm", "the eye on fm"},
		{"ed", "arch.txt", "ed", "the eye on fm"},
		{"fm", "arch.txt", "fm", "the eye on ed"},
		{"fm", "", "fm", "the frame ended"},
	} {
		fm, ed := &pane{name: "fm"}, &pane{name: "ed"}
		named := map[string]*pane{"fm": fm, "ed": ed}
		s := &studio{order: []*pane{fm, ed}, face: fm,
			unsaved: unsaved}
		s.eye = slices.Index(s.order, named[c.eye])
		os.Remove(unsaved) // as ed leaves it with nothing unsaved
		if c.unsaved != "" {
			state.Write(unsaved, c.unsaved)
		}
		_, done := s.handle(news{p: named[c.ends], ended: true})
		got := "the eye on " + s.order[s.eye].name
		if done {
			got = "the frame ended"
		}
		if got != c.want {
			t.Errorf("%s ends, %q unsaved: %s, want %s", c.ends,
				c.unsaved, got, c.want)
		}
	}
}

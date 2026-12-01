package outline

import "testing"

// TestClicked: a click names the word it is on, or the selection it is in.
func TestClicked(t *testing.T) {
	text := &Node{Kind: "text", Kids: []*Node{
		{Text: "the shell prints sh/o:24, a hit", Runs: []*Node{
			{Text: "the shell prints "},
			{Text: "sh/o:24", Sel: true},
			{Text: ", a hit"}}},
		{Text: "git log -p"},
	}}
	for _, c := range []struct {
		i, at int
		want  string
	}{
		{0, 5, "shell"},
		{0, 18, "sh/o:24"},
		{0, 10, ""},
		{1, 6, "log"},
		{1, 99, ""},
		{2, 1, ""},
	} {
		if got := Clicked(text, c.i, c.at); got != c.want {
			t.Errorf("line %d at %d: %q, want %q", c.i, c.at, got,
				c.want)
		}
	}
}

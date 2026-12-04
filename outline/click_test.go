package outline

import (
	"os"
	"path/filepath"
	"testing"
)

// TestClicked: a click names the selection it is in; else the file that
// the backticks around it, or its word, name from the text's own folder,
// a path from each folder above it too, as they stand or stripped; else
// the word it is on, as between two pairs of backticks.
func TestClicked(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{"sh/o", "design/eye", "design/@eye",
		"design/mouse"} {
		p := filepath.Join(root, f)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	text := &Node{ID: root + "/design/mouse", Kind: "text", Kids: []*Node{
		{Text: "the shell prints sh/o:24, a hit", Runs: []*Node{
			{Text: "the shell prints "},
			{Text: "sh/o:24", Sel: true},
			{Text: ", a hit"}}},
		{Text: "git log -p"},
		{Text: "`sh/o:/test -x/` (eye:3) reads, not sh, /sh/o, " +
			"`@eye`"},
		{Text: "opens [o](../sh/o), as fm"},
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
		{2, 13, root + "/sh/o"},
		{2, 19, root + "/design/eye:3"},
		{2, 27, "reads,"},
		{2, 37, "sh,"},
		{2, 42, "/sh/o,"},
		{2, 49, root + "/design/@eye"},
		{3, 8, root + "/sh/o"},
		{3, 14, root + "/sh/o"},
		{3, 24, "fm"},
		{4, 1, ""},
	} {
		if got := Clicked(text, c.i, c.at); got != c.want {
			t.Errorf("line %d at %d: %q, want %q", c.i, c.at, got,
				c.want)
		}
	}
}

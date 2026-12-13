package outline

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// marks are what a run of each kind is shown between.
var marks = map[string][2]string{
	"addr":   {"`", "`"},
	"strong": {"**", "**"},
	"name":   {"*", "*"},
	"mark":   {"‹", "›"},
}

// show is nodes as text, a line each, indented two spaces a level: kind,
// text, tags and line. A text with runs is written from them, with |
// before a bare run that would not show apart, and the text again after ≠
// if they differ.
func show(ns []*Node, depth int) string {
	s := ""
	for _, n := range ns {
		text, whole := n.Text, ""
		if len(n.Runs) > 0 {
			text = ""
			for i, r := range n.Runs {
				if r.Kind == "" && (r.Text == "" ||
					i > 0 && n.Runs[i-1].Kind == "") {
					text += "|"
				}
				m := marks[r.Kind]
				if r.To != "" && r.To != r.Text {
					m = [2]string{"[", "](" + r.To + ")"}
				}
				text += m[0] + r.Text + m[1]
				whole += r.Text
			}
			if whole != n.Text {
				text += " ≠ " + n.Text
			}
		}
		if len(n.Tags) > 0 {
			text += " [" + strings.Join(n.Tags, " ") + "]"
		}
		pad := strings.Repeat("  ", depth)
		line := n.ID[strings.LastIndex(n.ID, ":"):]
		s += pad + n.Kind + " " + text + "   " + line + "\n" +
			show(n.Kids, depth+1)
	}
	return s
}

// TestText: one note carried through, each rule in it once.
func TestText(t *testing.T) {
	in := `view: a program and its view
  1  a program says what to show,
     as nodes
  2  a view draws them

  program  the data and the cursor:
           what its verbs act on
  to the view      draw: the tree;
                   ask: a prompt
- [ ] a page next, nodes
      not cells
  - a pill or a chip
func (s *stream) Key() (Key, bool) {
	for {
		var m msg
	}
}
A program says what to show as nodes; a view draws them
and hands back what the person did.
* help is nodes a view
  lays out
state    [2]  cut:3
         mark:x
`
	want := `line view: a program and its view   :1
  line 1  a program says what to show, as nodes   :2
  line 2  a view draws them   :4
  line program  the data and the cursor: what its verbs act on   :6
  line to the view      draw: the tree; ask: a prompt   :8
line - [ ] a page next, nodes not cells   :10
  line - a pill or a chip   :12
line func (s *stream) Key() (Key, bool) {   :13
  line for {   :14
    line var m msg   :15
  line }   :16
line }   :17
line A program says what to show as nodes; a view draws them   :18
line and hands back what the person did.   :19
line * help is nodes a view lays out   :20
line state    [2]  cut:3 mark:x   :22
`
	if got := show(Text(strings.NewReader(in), "note"), 0); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// TestNotes: over every text file in sys, the nodes say what the file says.
func TestNotes(t *testing.T) {
	files, nodes := 0, 0
	root := "../.."
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "bin") {
			return filepath.SkipDir
		}
		b, err := os.ReadFile(p)
		if d.IsDir() || err != nil || bytes.IndexByte(b, 0) >= 0 {
			return nil
		}
		var said []string
		var walk func([]*Node)
		walk = func(ns []*Node) {
			for _, n := range ns {
				said = append(said, n.Text)
				nodes++
				walk(n.Kids)
			}
		}
		walk(Text(bytes.NewReader(b), p))
		got := strings.Fields(strings.Join(said, " "))
		want := strings.Fields(untab(string(b)))
		if strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("%s: the nodes say other than the file", p)
		}
		files++
		return nil
	})
	t.Logf("%d files, %d nodes", files, nodes)
}

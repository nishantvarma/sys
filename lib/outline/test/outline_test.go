package outline

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// What the tests share.

// lines is a text of these rows, one a line, without a last newline.
func lines(rows ...string) string { return strings.Join(rows, "\n") }

// text is these rows as a file holds them, each ended by a newline.
func text(rows ...string) string { return lines(rows...) + "\n" }

// rows are the lines of a file of testdata.
func rows(t *testing.T, name string) []string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

// folder is a new folder holding the files named, each with its text, in
// the folders their names say.
func folder(t *testing.T, files map[string]string) string {
	t.Helper()
	d := t.TempDir()
	for name, text := range files {
		p := filepath.Join(d, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

// why is what err says, or nothing for none.
func why(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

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

// shown is a view that is no terminal: it hands back keys in turn, and
// keeps each draw, a row a line, with > on the cursor's row, and what it was
// asked, a prompt a line.
type shown struct {
	keys  []Key
	draws []string
	asked string
}

func (s *shown) Draw(n *Node, status string, state []string) {
	d := ""
	for _, r := range n.Kids {
		if r.Cur {
			d += text("> " + r.Text)
		} else {
			d += text("  " + r.Text)
		}
	}
	s.draws = append(s.draws, d)
}

func (s *shown) Ask(string, string) (string, bool) { return "", false }
func (s *shown) Size() (int, int)                  { return 80, 24 }
func (s *shown) Copy(string) error                 { return nil }

func (s *shown) AskKey(prompt string) {
	s.asked += text(prompt)
}

func (s *shown) Key() (Key, bool) {
	if len(s.keys) == 0 {
		return Key{}, false
	}
	k := s.keys[0]
	s.keys = s.keys[1:]
	return k, true
}

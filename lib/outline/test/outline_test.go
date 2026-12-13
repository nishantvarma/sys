package outline

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "sys/lib/char"
)

// What the tests share.

// text is these rows as a file holds them, each ended by a newline.
func text(rows ...string) string { return strings.Join(rows, NL) + NL }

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
func (s *shown) Wake()                             {}
func (s *shown) Copy(string, string) error         { return nil }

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

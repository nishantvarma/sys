package outline

import (
	"strings"
	"testing"
)

// TestGo: one file carried through, each rule in it once.
func TestGo(t *testing.T) {
	in := `// Package outline is the tree a view draws.
package outline

import "io"

// Node is one thing to show (` + "`doc/design/view`" + `).
type Node struct {
	ID   string ` + "`json:\"id\"`" + ` // its address
	Kids []*Node
}

// Leaf is whether it holds none.
func (n *Node) Leaf() bool {
	return len(n.Kids) == 0
}

// View draws a tree.
type View interface {
	Size() (w, h int) // how much it shows
}

const (
	Measure = 72 // a page's
	Wide    = 79
)

var looks = map[string]string{
	"addr": "underline",
}

// Stream is a view at the other end
// of a stream.
func Stream(r io.Reader,
	w io.Writer) View {
	return nil
}
`
	want := "title package outline   :1\n" +
		"  para Package outline is the tree a view draws.   :1\n" +
		"type type *Node* struct   :6\n" +
		"  para Node is one thing to show " +
		"(`doc/design/view`).   :6\n" +
		"  value *ID* string   :8\n" +
		"    para its address   :8\n" +
		"  value *Kids* []*Node   :9\n" +
		"  func func (n *Node) *Leaf*() bool   :12\n" +
		"    para Leaf is whether it holds none.   :12\n" +
		"type type *View* interface   :17\n" +
		"  para View draws a tree.   :17\n" +
		"  func *Size*() (w, h int)   :19\n" +
		"    para how much it shows   :19\n" +
		"value const   :22\n" +
		"  value *Measure* = 72   :23\n" +
		"    para a page's   :23\n" +
		"  value *Wide* = 79   :24\n" +
		"value var *looks* = map[string]string   :27\n" +
		"func func *Stream*(r io.Reader, w io.Writer) View   :31\n" +
		"  para Stream is a view at the other end of a stream.   :31\n"
	ps, err := Go(strings.NewReader(in), "outline.go")
	if got := show(ps, 0); got != want || err != nil {
		t.Errorf("go, %v:\n%s\nwant:\n%s", err, got, want)
	}
}

// TestChunk: a tangle chunk, with no package clause, reads as one file.
func TestChunk(t *testing.T) {
	in := "// Node is one thing to show.\n" +
		"type Node struct {\n" +
		"\tText string\n" +
		"}\n"
	want := "type type *Node* struct   :1\n" +
		"  para Node is one thing to show.   :1\n" +
		"  value *Text* string   :3\n"
	ps, err := Go(strings.NewReader(in), "01-node.go")
	if got := show(ps, 0); got != want || err != nil {
		t.Errorf("a chunk, %v:\n%s\nwant:\n%s", err, got, want)
	}
}

// TestBroken: source reads as far as it parses, the error at the file's line.
func TestBroken(t *testing.T) {
	for _, c := range []struct{ name, in, want, err string }{
		{"tree.go", `package outline

type Tree[K comparable, V any] struct{}

func (t *Tree[K, V]) Leaf() {}

func Draw() {
`, `title package outline   :1
type type *Tree*[K comparable, V any] struct   :3
  func func (t *Tree[K, V]) *Leaf*()   :5
func func *Draw*()   :7
`, "tree.go:7: expected '}', found 'EOF'"},
		{"01-draw.go", "func Draw() {\n\tn :=\n}\n",
			"func func *Draw*()   :1\n",
			"01-draw.go:3: expected operand, found '}'"},
	} {
		ps, err := Go(strings.NewReader(c.in), c.name)
		if got := show(ps, 0); got != c.want || why(err) != c.err {
			t.Errorf("%s, %v:\n%s\nwant %s:\n%s", c.name, err, got,
				c.err, c.want)
		}
	}
}

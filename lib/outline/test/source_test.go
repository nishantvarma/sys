package outline

import (
	"strings"
	"testing"
)

// The rules of Go, in the order of its comment, each shown by the least of
// one program, a view and the tree it draws.
func TestGo(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		// the title is the package clause, its doc under it
		{text("// Package view draws.", "package view"),
			text("title package view   :1",
				"  para Package view draws.   :1")},
		// a type holds its fields, and its methods where they stand
		{text("type Node struct {", "\tID string `json:\"id\"`", "}",
			"", "func (n *Node) Leaf() bool {",
			"\treturn true", "}"),
			text("type type *Node* struct   :1",
				"  value *ID* string   :2",
				"  func func (n *Node) *Leaf*() bool   :5")},
		// a generic type too
		{text("type Tree[K, V any] struct{}",
			"func (t *Tree[K, V]) Leaf() {}"),
			text("type type *Tree*[K, V any] struct   :1",
				"  func func (t *Tree[K, V]) *Leaf*()   :2")},
		// an interface holds its methods
		{text("type View interface {", "\tKey() rune", "}"),
			text("type type *View* interface   :1",
				"  func *Key*() rune   :2")},
		// a func is its line as written, up to its body
		{text("func Draw(n *Node,", "\tw int) {", "}"),
			text("func func *Draw*(n *Node, w int)   :1")},
		// a value is its first line
		{text("var looks = map[string]string{", "\t\"o\": \"opens\",",
			"}"),
			text("value var *looks* = map[string]string   :1")},
		// a group is its word, with its specs under it
		{text("const (", "\tWide = 79", "\tHigh = 24", ")"),
			text("value const   :1", "  value *Wide* = 79   :2",
				"  value *High* = 24   :3")},
		// an import is none of these
		{text("package view", `import "io"`),
			text("title package view   :1")},
		// a doc is read as a note, and its first line is the address
		{text("// Draw draws", "// the tree (`sh/o`).", "func Draw()"),
			text("func func *Draw*()   :1",
				"  para Draw draws the tree (`sh/o`).   :1")},
		// a comment after a field or a value is its doc
		{text("type Node struct {", "\tID string // its address", "}",
			"const (", "\tWide = 79 // a page's", ")"),
			text("type type *Node* struct   :1",
				"  value *ID* string   :2",
				"    para its address   :2",
				"value const   :4", "  value *Wide* = 79   :5",
				"    para a page's   :5")},
	} {
		ps, err := Go(strings.NewReader(c.in), "view.go")
		if got := show(ps, 0); got != c.want || err != nil {
			t.Errorf("%q, %v:\n%s\nwant:\n%s", c.in, err, got,
				c.want)
		}
	}
}

// Source reads as far as it parses, and the error says where it stops, as
// the file numbers its lines.
func TestBroken(t *testing.T) {
	for _, c := range []struct{ in, want, err string }{
		// a file
		{text("package view", "func Draw() {"),
			text("title package view   :1",
				"func func *Draw*()   :2"),
			"view.go:2: expected '}', found 'EOF'"},
		// a chunk, which has no package clause
		{text("func Draw() {", "\tn :=", "}"),
			text("func func *Draw*()   :1"),
			"view.go:3: expected operand, found '}'"},
	} {
		ps, err := Go(strings.NewReader(c.in), "view.go")
		if got := show(ps, 0); got != c.want || why(err) != c.err {
			t.Errorf("%q, %v:\n%s\nwant %s:\n%s", c.in, err, got,
				c.err, c.want)
		}
	}
}

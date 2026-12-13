package format_test

import (
	"strings"
	"testing"

	"sys/lib/format"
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
		{text("type Node struct {", "  ID string `json`", "}",
			"", "func (n *Node) Leaf() bool {",
			"  return true", "}"),
			text("type type *Node* struct   :1",
				"  value *ID* string   :2",
				"  func func (n *Node) *Leaf*() bool   :5")},
		// a generic type too
		{text("type Tree[K, V any] struct{}",
			"func (t *Tree[K, V]) Leaf() {}"),
			text("type type *Tree*[K, V any] struct   :1",
				"  func func (t *Tree[K, V]) *Leaf*()   :2")},
		// an interface holds its methods
		{text("type View interface {", "  Key() rune", "}"),
			text("type type *View* interface   :1",
				"  func *Key*() rune   :2")},
		// a func is its line as written, up to its body
		{text("func Draw(n *Node,", "  w int) {", "}"),
			text("func func *Draw*(n *Node, w int)   :1")},
		// a value is its first line
		{text("var looks = map[string]string{", `  "o": "opens",`,
			"}"),
			text("value var *looks* = map[string]string   :1")},
		// a group is its word, with its specs under it
		{text("const (", "  Wide = 79", "  High = 24", ")"),
			text("value const   :1", "  value *Wide* = 79   :2",
				"  value *High* = 24   :3")},
		// an import is none of these
		{text("package view", `import "io"`),
			text("title package view   :1")},
		// a doc is read as a note, and its first line is the address
		{text("// Draw draws", "// the tree (`sh/o`).", "func Draw()"),
			text("func func *Draw*()   :1",
				"  para Draw draws the tree (`sh/o`).   :1")},
		// but for a directive to a tool, which is no text
		{text("// page is a page's text.", "//",
			"//go:embed page.txt", "var page string"),
			text("value var *page* string   :1",
				"  para page is a page's text.   :1")},
		// a comment after a field or a value is its doc
		{text("type Node struct {", "  ID string // its address", "}",
			"const (", "  Wide = 79 // a page's", ")"),
			text("type type *Node* struct   :1",
				"  value *ID* string   :2",
				"    para its address   :2",
				"value const   :4", "  value *Wide* = 79   :5",
				"    para a page's   :5")},
		// source reads as far as it parses, and an error says where it
		// stops
		{text("package view", "func Draw() {"),
			text("title package view   :1",
				"func func *Draw*()   :2",
				"view.go:2: expected '}', found 'EOF'")},
		// as the file numbers its lines, a chunk with no package too
		{text("func Draw() {", "  n :=", "}"),
			text("func func *Draw*()   :1",
				"view.go:3: expected operand, found '}'")},
	} {
		got := tree(format.Go(strings.NewReader(c.in), "view.go"))
		if got != c.want {
			t.Error(text(c.in, "reads as", got, "want", c.want))
		}
	}
}

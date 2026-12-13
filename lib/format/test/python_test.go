package format_test

import (
	"strings"
	"testing"

	"sys/lib/format"
)

// The rules of Python, each shown by the least of one program, a view and the
// tree it draws.
func TestPython(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		// the title is the module's docstring, which is read as a note
		{text(`"""view draws.`, "", `a tree a line."""`),
			text("title view draws.   :1",
				"para a tree a line.   :3")},
		// a class holds its fields and its defs, after its docstring
		{text("class Node(Tree):", `    """a line."""`,
			"    kids = []", "    def leaf(self): pass"),
			text("type class *Node*(Tree)   :1",
				"  para a line.   :2",
				"  value *kids* = []   :3",
				"  func def *leaf*()   :4")},
		// a def is its line, but for a default that is long
		{text("def draw(tree, *, w=79, look={'o': 'opens'}): pass"),
			text("func def *draw*(tree, *, w=79, look=…)   :1")},
		// what decorates it is of its line
		{text("@cache", "def draw(): pass"),
			text("func @cache def *draw*()   :1")},
		// an error says where it stops
		{text("def draw(:"), text("view.py:1: invalid syntax")},
	} {
		got := tree(format.Python(strings.NewReader(c.in), "view.py"))
		if got != c.want {
			t.Error(text(c.in, "reads as", got, "want", c.want))
		}
	}
}

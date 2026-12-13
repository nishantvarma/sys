package outline

import (
	"strings"
	"testing"
)

// tree is a tree of kind, a line for each word.
func tree(kind, words string) *Node {
	n := &Node{Kind: kind}
	for _, w := range strings.Fields(words) {
		n.Kids = append(n.Kids, &Node{Text: w})
	}
	return n
}

// Stand is how many lines of a text stand at its start and at its end, and
// Keep puts them back round the others.
func TestStand(t *testing.T) {
	draw := tree("text", "view draw ask")
	for _, c := range []struct {
		was, now   *Node
		head, tail int
	}{
		{draw, tree("text", "view key ask"), 1, 1},
		{draw, tree("text", "view key draw ask"), 1, 2},
		{draw, tree("text", "view ask"), 1, 1},
		{draw, tree("text", "view draw ask"), 3, 0},
		{draw, tree("text", "key"), 0, 0},
		{tree("text", "view view"), tree("text", "view"), 1, 0},
		{draw, tree("outline", "view draw ask"), 0, 0},
		{tree("outline", "view draw ask"), draw, 0, 0},
		{nil, draw, 0, 0},
	} {
		head, tail := Stand(c.was, c.now)
		sent := &Node{Kids: c.now.Kids[head : len(c.now.Kids)-tail]}
		Keep(sent, c.was, head, tail)
		got, want := said(sent.Kids), said(c.now.Kids)
		if head != c.head || tail != c.tail || got != want {
			t.Errorf("%s: %d and %d stand, and it is %s;"+
				" want %d and %d", want, head, tail, got,
				c.head, c.tail)
		}
	}
}

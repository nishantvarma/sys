package outline

import (
	"slices"
	"strings"
	"testing"
)

// held is the ids of the nodes of a tree that hold the cursor.
func held(n *Node) []string {
	var ids []string
	if n.Cur {
		ids = append(ids, n.ID)
	}
	for _, k := range n.Kids {
		ids = append(ids, held(k)...)
	}
	return ids
}

// Place puts the cursor on the node a path of kids leads to and takes it
// off every other, and Cursor is that path.
func TestCursor(t *testing.T) {
	for _, c := range []struct {
		at   []int
		want string
	}{
		{nil, ""},
		{[]int{0}, "view"},
		{[]int{0, 1}, "ask"},
		{[]int{1}, "key"},
	} {
		n := &Node{ID: "program", Kids: []*Node{
			{ID: "view", Kids: []*Node{
				{ID: "draw", Cur: true},
				{ID: "ask"}}},
			{ID: "key"}}}
		Place(n, c.at)
		got := strings.Join(held(n), " ")
		if got != c.want || !slices.Equal(Cursor(n), c.at) {
			t.Errorf("%v: %q holds it, Cursor %v; want %q", c.at,
				got, Cursor(n), c.want)
		}
	}
}

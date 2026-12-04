package outline

import (
	"slices"
	"strings"
	"testing"
)

// TestCursor: the cursor is where Cursor says, a path of kids, and Place
// puts it there and takes it off every other node.
func TestCursor(t *testing.T) {
	for _, c := range []struct {
		at   []int
		want string // the nodes that hold the cursor, once placed
	}{
		{nil, ""},
		{[]int{0}, "/n:1"},
		{[]int{0, 1}, "/n:3"},
		{[]int{1}, "/n:5"},
	} {
		n := &Node{ID: "/n", Kids: []*Node{
			{ID: "/n:1", Kids: []*Node{{ID: "/n:2", Cur: true},
				{ID: "/n:3"}}},
			{ID: "/n:5"},
		}}
		Place(n, c.at)
		var held []string
		var walk func(k *Node)
		walk = func(k *Node) {
			if k.Cur {
				held = append(held, k.ID)
			}
			for _, kid := range k.Kids {
				walk(kid)
			}
		}
		walk(n)
		if got := strings.Join(held, " "); got != c.want ||
			!slices.Equal(Cursor(n), c.at) {
			t.Errorf("%v: holds %q, Cursor %v; want %q", c.at, got,
				Cursor(n), c.want)
		}
	}
}

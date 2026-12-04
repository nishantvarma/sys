package outline

// Cursor is where the cursor is in a tree: the index of each kid, down
// from n, to the first node that holds it; nil for none.
func Cursor(n *Node) []int {
	for i, k := range n.Kids {
		if k.Cur {
			return []int{i}
		}
		if at := Cursor(k); at != nil {
			return append([]int{i}, at...)
		}
	}
	return nil
}

// Place puts the cursor of tree n where Cursor says it is, at, and takes
// it off every other node.
func Place(n *Node, at []int) {
	var off func(k *Node)
	off = func(k *Node) {
		k.Cur = false
		for _, c := range k.Kids {
			off(c)
		}
	}
	off(n)
	for _, i := range at {
		n = n.Kids[i]
	}
	n.Cur = len(at) > 0
}

// Cursor is where the cursor is in a tree: the index of each kid on the
// way down from n to the first node that holds it, or nil for none.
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

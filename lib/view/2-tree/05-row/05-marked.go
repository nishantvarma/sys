// marked is the node the program drew the cursor on (tree.Cursor), nil for
// none.
func (v *Term) marked() *tree.Node {
	n := v.last
	for _, i := range tree.Cursor(n) {
		n = n.Kids[i]
	}
	if n == v.last {
		return nil
	}
	return n
}

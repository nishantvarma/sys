// marked is the node the program drew the cursor on (outline.Cursor), nil for
// none.
func (v *Term) marked() *outline.Node {
	n := v.last
	for _, i := range outline.Cursor(n) {
		n = n.Kids[i]
	}
	if n == v.last {
		return nil
	}
	return n
}

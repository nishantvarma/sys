func held(n *outline.Node) []*outline.Node {
	if lead(n) != nil {
		return n.Kids[1:]
	}
	return n.Kids
}

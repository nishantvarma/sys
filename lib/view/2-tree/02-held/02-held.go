func held(n *tree.Node) []*tree.Node {
	if lead(n) != nil {
		return n.Kids[1:]
	}
	return n.Kids
}

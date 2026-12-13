func holds(n *outline.Node, id string) bool {
	if n == nil {
		return false
	}
	for _, k := range n.Kids {
		if k.ID == id || holds(k, id) {
			return true
		}
	}
	return false
}

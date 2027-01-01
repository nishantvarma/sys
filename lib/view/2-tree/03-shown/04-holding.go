func (v *Term) holding(n *tree.Node) []*tree.Node {
	if v.isWhole(n) {
		return holds(n)
	}
	return branches(n)
}

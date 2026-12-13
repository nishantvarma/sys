func (v *Term) holding(n *outline.Node) []*outline.Node {
	if v.isWhole(n) {
		return holds(n)
	}
	return branches(n)
}

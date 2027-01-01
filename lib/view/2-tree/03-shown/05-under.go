func (v *Term) under(n *tree.Node) []*tree.Node {
	if v.isFolded(n) {
		return nil
	}
	return v.holding(n)
}

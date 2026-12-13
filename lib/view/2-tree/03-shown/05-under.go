func (v *Term) under(n *outline.Node) []*outline.Node {
	if v.isFolded(n) {
		return nil
	}
	return v.holding(n)
}

func (v *Term) isFolded(n *outline.Node) bool {
	return v.folded[n.ID]
}

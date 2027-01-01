func (v *Term) isFolded(n *tree.Node) bool {
	return v.folded[n.ID]
}

func (v *Term) inWhole(n *tree.Node) bool {
	return v.isOutline() && len(holds(n)) == 0 && v.isWhole(n)
}

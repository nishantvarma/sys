func (v *Term) inWhole(n *outline.Node) bool {
	return v.isOutline() && len(holds(n)) == 0 && v.isWhole(n)
}

// more shows part n one step more, and reports whether it could.
func (v *Term) more(n *outline.Node) bool {
	switch {
	case v.isFolded(n):
		v.folded[n.ID] = false
	case !v.isWhole(n) && v.hides(n):
		v.whole[n.ID] = true
	default:
		return false
	}
	return true
}

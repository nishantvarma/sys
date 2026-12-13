// less shows part n one step less, and reports whether it could.
func (v *Term) less(n *outline.Node) bool {
	switch {
	case v.cuts(n):
		v.whole[n.ID] = false
	case v.shuts(n):
		v.folded[n.ID] = true
	default:
		return false
	}
	return true
}

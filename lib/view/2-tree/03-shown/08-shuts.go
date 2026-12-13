// shuts is whether part n is open, and less would fold it.
func (v *Term) shuts(n *outline.Node) bool {
	return !v.isFolded(n) && len(branches(n)) > 0
}

// cuts is whether part n is shown whole, and less would cut it short.
func (v *Term) cuts(n *outline.Node) bool {
	return v.isWhole(n) && v.hides(n)
}

// cuts is whether part n holds others, is shown whole, and less would cut it
// short.
func (v *Term) cuts(n *tree.Node) bool {
	return len(holds(n)) > 0 && v.isWhole(n) && v.hides(n)
}

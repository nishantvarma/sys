// isWhole is whether n shows whole: as a key left it, else a part starts whole
// and a leaf as the part it is under.
func (v *Term) isWhole(n *outline.Node) bool {
	w, set := v.whole[n.ID]
	p := v.up[n]
	switch {
	case set:
		return w
	case len(holds(n)) > 0 || p == nil:
		return true
	}
	return v.isWhole(p)
}

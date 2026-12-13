// rowOf is the row a part is drawn on: its own, or the part's it stands beside
// (beside). An outline's paragraph at the top, which it does not show, is on
// the row before it, as ed's cursor is in the part above.
func (v *Term) rowOf(n *outline.Node) *outline.Node {
	for p := v.up[n]; p != nil && p != v.last && v.beside(n, p); {
		n, p = p, v.up[p]
	}
	if !v.isOutline() || !v.beside(n, v.last) {
		return n
	}
	top := v.last.Kids
	for i := slices.Index(top, n) - 1; i >= 0; i-- {
		if !v.beside(top[i], v.last) {
			return top[i]
		}
	}
	return n
}

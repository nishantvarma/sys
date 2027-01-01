func (v *Term) reveal(n *tree.Node) {
	for p := v.up[v.rowOf(n)]; p != nil && p != v.last; p = v.up[p] {
		v.folded[p.ID] = false
	}
}

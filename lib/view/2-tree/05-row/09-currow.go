func (v *Term) curRow(rows []*tree.Node) int {
	return max(0, slices.Index(rows, v.cursor(rows)))
}

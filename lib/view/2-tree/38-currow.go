func (v *Term) curRow(rows []*outline.Node) int {
	return max(0, slices.Index(rows, v.cursor(rows)))
}

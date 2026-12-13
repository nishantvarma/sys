// where is the node the head names: the cursor's row, else the tree. A
// picture, or a row that names no place (outline.Placed), such as a diff's
// removed line, names the tree.
func (v *Term) where() *outline.Node {
	rows := v.rows()
	if v.isPicture() || len(rows) == 0 {
		return v.last
	}
	if r := rows[v.curRow(rows)]; outline.Placed(r.ID) {
		return r
	}
	return v.last
}

// Size is the terminal's columns and rows.
func (t *Term) Size() (cols, rows int) {
	return t.cols, t.rows
}

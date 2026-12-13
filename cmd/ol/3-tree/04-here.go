// here is the place a move's row names, else the address the lens is on: what
// enter opens, and where mark puts the cursor when a tree made again lacks the
// row.
func (l *lensing) here() string {
	if outline.Placed(l.row) {
		return l.row
	}
	return l.at
}

// here is where the lens's cursor is: the place its row names, a move's,
// else the address the lens is on, cur as it last read it. A move moves
// the cursor and never the lens (reach), so here is what enter opens, and
// the line the cursor goes back to when the tree is made again without the
// row it was on.
func (l *lensing) here() string {
	if outline.Placed(l.row) {
		return l.row
	}
	return l.at
}

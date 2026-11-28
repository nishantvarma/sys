// reach puts the lens's cursor on the node a key moved it to, and the lens
// on the place the node names; while its pane has the eye it says the
// place to cur, as fm says its row: ed beside it goes to the line, and the
// shell and e go there too. A row of the tree that names no place, a
// diff's removed line or its head, holds the cursor and says nothing.
// false for a node that is neither: a file gone.
func (l *lensing) reach(id string) bool {
	path, _ := outline.Address(id)
	place := filepath.IsAbs(path)
	if place {
		_, err := os.Stat(path)
		place = err == nil
	}
	if !place && !holds(l.made.tree, id) {
		return false
	}
	l.row = id
	if place {
		l.at = id
		if l.on && state.Write(l.curf, id) == nil {
			l.said = id
		}
	}
	return true
}

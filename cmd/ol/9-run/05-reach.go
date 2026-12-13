// reach puts the cursor on the node id a key moved to, and while the pane has
// the eye it says the node's place to cur, as fm says its row, so ed beside it
// goes to the line. But not on a folder: fm is a folder's outline, the one
// that picks, so a move in the lens there is its own. A row that names no
// place, a diff's removed line or its head, holds the cursor and says nothing.
// It is false for a node that is neither a place nor a row, as for a file
// gone.
func (l *lensing) reach(id string, th thing) bool {
	place := outline.Placed(id)
	if place {
		path, _ := outline.Address(id)
		_, err := os.Stat(path)
		place = err == nil
	}
	if !place && !holds(l.made.tree, id) {
		return false
	}
	l.row = id
	if place && l.on && !th.dir && state.Write(l.curf, id) == nil {
		l.said = id
	}
	return true
}

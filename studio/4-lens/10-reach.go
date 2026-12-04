// reach puts the lens's cursor on the node a key moved it to, in the tree
// of th, the thing it is on; while its pane has the eye it says the place
// the node names to cur, as fm says its row: ed beside it goes to the
// line, and the shell and e go there too. But not on a folder: fm is a
// folder's outline, the one that picks, and the lens there a view of it,
// so a move is the lens's own, and enter opens what the row names
// (opens). A move moves the cursor and never the lens, which stays on what
// it is on, a note or a folder, whose rows name the files in it (here). A
// row of the tree that names no place, a diff's removed line or its head,
// holds the cursor and says nothing. false for a node that is neither: a
// file gone.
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

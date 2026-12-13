// reach puts the cursor on the node a key is on, and while the pane has the
// eye it says the node's place to cur, as fm says its row, so ed beside it
// goes to the line. A right click, a key and a node in one, says it from any
// pane, so that - comes back to the line of the link. But not on a folder: fm
// is a folder's outline, the one that picks, so a move in the lens there is
// its own. A row that names no place, a diff's removed line or its head, holds
// the cursor and says nothing. It is false for a node that is neither a place
// nor a row, as for a file gone.
func (l *lensing) reach(ev outline.Key, th thing) bool {
	place := outline.Placed(ev.Node)
	if place {
		path, _ := outline.Address(ev.Node)
		_, err := os.Stat(path)
		place = err == nil
	}
	if !place && trail(l.made.tree.Kids, ev.Node) == nil {
		return false
	}
	l.row = ev.Node
	if place && (l.on || ev.Name != "") && !th.dir &&
		state.Write(l.curf, ev.Node) == nil {
		l.said = ev.Node
	}
	return true
}

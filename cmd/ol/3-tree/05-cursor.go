// cursor is the row the lens's cursor is on: the one a move put it on, while
// the tree holds it, even before mark runs, for a right click is a move and
// enter in one key; else the one mark put it on, else the first, where a view
// puts the cursor then; "" for none.
func (l *lensing) cursor() string {
	t := l.made.tree
	if trail(t.Kids, l.row) != nil {
		return l.row
	}
	at := ""
	every(t.Kids, func(n *outline.Node) {
		if n.Cur || at == "" {
			at = n.ID
		}
	})
	return at
}

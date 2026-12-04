// openBelow is o: a line opened below; while v extends, the selection's
// ends trade places instead, as o does in vim's visual mode, so the next
// motion moves the other end.
func (e *editor) openBelow() {
	if e.ext {
		e.caret.anchor, e.caret.head = e.caret.head, e.caret.anchor
		e.goal = e.caret.head.col
		return
	}
	e.open(false)
}

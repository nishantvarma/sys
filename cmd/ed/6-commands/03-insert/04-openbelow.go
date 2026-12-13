// openBelow is o. While v extends, it trades the selection's ends
// instead, as in vim's visual mode.
func (e *editor) openBelow() {
	if e.ext {
		e.caret.anchor, e.caret.head = e.caret.head, e.caret.anchor
		e.goal = e.caret.head.col
		return
	}
	e.open(false)
}

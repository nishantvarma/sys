// collapse lets the selection go, a caret on its head; one that held more
// than the rune under the caret is kept for ' (leave).
func (e *editor) collapse() {
	if e.caret.anchor != e.caret.head {
		e.leave()
	}
	e.caret.anchor = e.caret.head
	e.ext = false
}

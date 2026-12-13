// collapse leaves a caret on the head. A selection that held more than one
// rune is kept for ' (leave).
func (e *editor) collapse() {
	if e.caret.anchor != e.caret.head {
		e.leave()
	}
	e.caret.anchor = e.caret.head
	e.ext = false
}

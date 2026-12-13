// collapse leaves a caret on the head. What was selected is kept for '
// (leave).
func (e *editor) collapse() {
	if !e.caret.bare() {
		e.leave()
	}
	e.caret = sel{e.caret.head, e.caret.head, false}
	e.ext = false
}

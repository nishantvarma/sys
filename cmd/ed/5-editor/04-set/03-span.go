// span selects from a to c, with the cursor on c. With ext set the anchor
// stays.
func (e *editor) span(a, c pos) {
	if e.ext {
		a = e.caret.anchor
	}
	e.caret, e.goal = taken(a, c), c.col
}

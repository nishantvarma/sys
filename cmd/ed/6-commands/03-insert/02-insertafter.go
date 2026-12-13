// insertAfter is a: it inserts after the selection, whichever end the head
// is, as i does before it.
func (e *editor) insertAfter() {
	_, c := e.rng()
	e.insertAt(pos{c.line, c.col + 1})
}

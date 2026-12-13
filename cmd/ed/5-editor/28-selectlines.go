// selectLines selects lines a to c, whole: the cursor is on the last break, or
// where c is above a on the first letter.
func (e *editor) selectLines(a, c int) {
	from, to := pos{a, 0}, lineEnd(e.b, pos{c, 0})
	if c < a {
		from, to = lineEnd(e.b, pos{a, 0}), pos{c, 0}
	}
	e.caret = taken(from, to)
}

// selectAll is % and ctrl-a. It selects to the last rune, or past it in
// insert, where the ends sit between runes.
func (e *editor) selectAll() {
	last := e.b.last()
	e.caret.anchor = pos{0, 0}
	e.caret.head = e.b.clamp(pos{last, e.b.lineLen(last)},
		e.mode.pastEnd())
}

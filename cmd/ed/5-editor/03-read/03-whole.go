// whole reports whether the selection is whole lines: one end at a line's
// start, the other on the break of that line or one below. A caret on a blank
// line is not, though the break is all that line is, for no key took it.
func (e *editor) whole() bool {
	a, c := order(e.caret.anchor, e.caret.head)
	return e.mode == normal && !e.caret.bare() &&
		a.col == 0 && c.col == e.b.lineLen(c.line)
}

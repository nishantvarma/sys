// newLineAbove is enter: a blank line above the cursor, staying in normal
// mode, since enter, unlike O, is not for typing.
func (e *editor) newLineAbove() {
	e.b.snapshot(e.caret)
	p := e.head()
	e.b.openLine(p.line - 1)
	e.place(pos{p.line + 1, p.col})
}

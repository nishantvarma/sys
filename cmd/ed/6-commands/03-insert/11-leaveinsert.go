// leaveInsert goes back to normal. A caret steps back onto the last typed
// rune, as in vim; a selection stays on the runes it held (kept).
func (e *editor) leaveInsert() {
	caret := e.caret.bare()
	e.caret = e.kept()
	e.mode, e.owed = normal, false
	if caret {
		h := e.head()
		e.place(pos{h.line, h.col - 1})
	}
}

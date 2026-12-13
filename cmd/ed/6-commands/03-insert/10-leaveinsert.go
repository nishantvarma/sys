// leaveInsert goes back to normal. A caret steps back onto the last typed
// rune, as in vim; a selection stays on the runes it held (kept).
func (e *editor) leaveInsert() {
	caret := e.caret.anchor == e.caret.head
	e.caret = e.kept()
	e.mode, e.owed = e.nor, false
	if caret {
		h := e.head()
		e.place(pos{h.line, h.col - 1})
	}
}

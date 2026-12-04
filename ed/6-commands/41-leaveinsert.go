// leaveInsert goes back to normal: a caret steps onto the last typed
// rune, Vim-style; a selection, as shift or a drag leaves one, stays on
// the runes it held, for the verbs (kept).
func (e *editor) leaveInsert() {
	caret := e.caret.anchor == e.caret.head
	e.caret = e.kept()
	e.mode, e.owed = e.nor, false
	if caret {
		h := e.head()
		e.place(pos{h.line, h.col - 1})
	}
}

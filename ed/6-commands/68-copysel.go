// copySel is ctrl-c: a plain editor's copy, which keeps the selection
// where y lets it go, and in insert only a selection, for a caret there
// sits between runes and holds none.
func (e *editor) copySel() {
	if e.mode == e.ins && e.caret.anchor == e.caret.head {
		return
	}
	e.copy()
}

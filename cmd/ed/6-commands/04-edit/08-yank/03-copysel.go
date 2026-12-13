// copySel is ctrl-c: a copy that keeps the selection, where y lets it go.
// In insert a caret holds no rune, so it copies only a selection.
func (e *editor) copySel() {
	if e.mode == insert && e.caret.bare() {
		return
	}
	e.copy()
}

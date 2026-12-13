// cutSel is ctrl-x: d, with the clipboard as well as the register. In
// insert it cuts only a selection, as copySel does.
func (e *editor) cutSel() {
	switch {
	case e.mode != insert:
		e.del()
	case e.caret.bare():
		return
	default:
		e.reg = e.cut()
	}
	e.clip()
}

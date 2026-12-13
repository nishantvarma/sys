// cutSel is ctrl-x: d, with the clipboard as well as the register. In
// insert it cuts only a selection, as copySel does.
func (e *editor) cutSel() {
	a, c := e.rng()
	switch {
	case e.mode != e.ins:
		e.del()
	case e.caret.anchor == e.caret.head:
		return
	default:
		e.pay()
		e.reg = e.b.cut(a, c)
		e.place(a)
	}
	if err := e.ui.Copy(string(e.reg)); err != nil {
		e.msg = "not on the clipboard: " + err.Error()
	}
}

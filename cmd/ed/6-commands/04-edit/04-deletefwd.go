// deleteFwd is delete. In insert it deletes the selection, or else the
// rune after the caret; at a line's end that rune is the break. In normal
// it is d.
func (e *editor) deleteFwd() {
	if e.mode != e.ins {
		e.del()
		return
	}
	a, c := e.rng()
	if e.caret.anchor == e.caret.head && fwd(e.b, a) == a {
		return // the text's end: nothing after the caret
	}
	e.pay()
	e.b.cut(a, c)
	e.place(a)
}

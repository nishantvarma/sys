// deleteFwd is delete: in insert the selection, or else the rune after the
// caret, which at a line's end is its break, the next line joining on, as
// backspace takes the one before; in normal, where the caret holds its
// rune, d.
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

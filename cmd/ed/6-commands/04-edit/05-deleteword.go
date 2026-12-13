// deleteWord is ctrl-backspace and ctrl-delete, in insert: it deletes the
// selection, or else what ctrl and the arrow would cross. It keeps no
// register, like backspace.
func (e *editor) deleteWord(back bool) {
	if e.caret.anchor == e.caret.head {
		step := wordAfter
		if back {
			step = wordBefore
		}
		e.caret.head = step(e.b, e.head())
	}
	if e.caret.anchor == e.caret.head {
		return // the text's start or end: no word to take
	}
	a, c := e.rng()
	e.pay()
	e.b.cut(a, c)
	e.place(a)
}

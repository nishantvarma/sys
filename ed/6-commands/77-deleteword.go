// deleteWord is ctrl and backspace or delete, in insert: the selection,
// or else what ctrl and the arrow would cross from the caret, the word
// before it or after it, or a line's break at its start or end. Like
// backspace and delete it keeps no register.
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

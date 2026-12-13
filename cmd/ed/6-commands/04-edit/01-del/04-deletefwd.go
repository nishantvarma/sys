// deleteFwd is delete: d in normal, and in insert what is after the caret, a
// rune or the line's break.
func (e *editor) deleteFwd() {
	if e.mode == insert {
		e.deleteTo(fwd)
	} else {
		e.del()
	}
}

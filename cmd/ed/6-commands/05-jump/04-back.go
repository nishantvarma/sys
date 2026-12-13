// back is ': it trades the selection for the one the last leave kept, so a
// second ' trades them back. That one is kept by line and column, not
// carried through edits, so it is clamped to the text.
func (e *editor) back() {
	e.caret, e.before = e.before, e.caret
	e.caret.anchor = e.b.clamp(e.caret.anchor, true)
	e.caret.head = e.b.clamp(e.caret.head, true)
	e.goal = e.caret.head.col
}

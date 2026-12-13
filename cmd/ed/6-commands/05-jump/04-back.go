// back is ': it trades the selection for the one the last leave kept, so a
// second ' trades them back. That one is kept by line and column, not
// carried through edits, so it is clamped to the text.
func (e *editor) back() {
	was := e.caret
	e.caret = sel{e.b.clamp(e.before.anchor, true),
		e.b.clamp(e.before.head, true)}
	e.before = was
	e.goal = e.caret.head.col
}

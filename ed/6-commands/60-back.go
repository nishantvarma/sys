// back is ': the selection kept by the last leave traded for the one now,
// so ' ' comes back. It is kept by line and column, not carried through
// edits, so after one it is clamped to the text.
func (e *editor) back() {
	was := e.caret
	e.caret = sel{e.b.clamp(e.before.anchor, true),
		e.b.clamp(e.before.head, true)}
	e.before = was
	e.goal = e.caret.head.col
}

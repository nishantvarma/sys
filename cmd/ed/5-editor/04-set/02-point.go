// point moves the head to p. With ext set the anchor stays, so the motion
// grows or shrinks the selection, and the head may cross the anchor, as
// rng orders the ends. In an insert what is typed from there on is undone by
// itself, as in a plain editor, so its first edit takes a snapshot (pay).
func (e *editor) point(p pos) {
	e.owed = e.owed || e.mode == insert
	if !e.ext {
		e.place(p)
		return
	}
	e.caret.head = e.b.clamp(p, e.mode.pastEnd())
	e.goal = e.caret.head.col
}

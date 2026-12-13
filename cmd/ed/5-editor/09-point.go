// point moves the head to p. With ext set the anchor stays, so the motion
// grows or shrinks the selection, and the head may cross the anchor, as
// rng orders the ends.
func (e *editor) point(p pos) {
	if !e.ext {
		e.place(p)
		return
	}
	e.caret.head = e.b.clamp(p, e.mode.pastEnd())
	e.goal = e.caret.head.col
}

// startInsert enters insert at p. The caller has taken the snapshot, or
// leaves it owed (insertAt).
func (e *editor) startInsert(p pos) {
	p = e.b.clamp(p, true)
	e.caret.anchor, e.caret.head = p, p
	e.ext = false
	e.goal = p.col
	e.mode = e.ins
}

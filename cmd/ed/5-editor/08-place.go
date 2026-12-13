func (e *editor) place(p pos) {
	p = e.b.clamp(p, e.mode.pastEnd())
	e.caret = sel{p, p, false}
	e.ext = false
	e.goal = p.col
}

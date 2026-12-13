func (e *editor) deleteLines() {
	a, c := e.rng()
	e.selectLines(a.line, c.line)
	e.del()
}

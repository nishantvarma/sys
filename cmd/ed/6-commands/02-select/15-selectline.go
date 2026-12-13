// selectLine is x: the head's line, or on whole lines one more below, as far
// as the text goes.
func (e *editor) selectLine() {
	a, c := e.head(), e.head()
	if e.whole() {
		a, c = e.rng()
		c.line = min(c.line+1, e.b.last())
	}
	e.selectLines(a.line, c.line)
}

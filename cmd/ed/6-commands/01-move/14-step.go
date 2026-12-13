// step moves the cursor along motion m. Normal mode cannot rest on a line
// break, and clamp would pull a landing there back, undoing a forward
// wrap, so step runs the motion once more.
func (e *editor) step(m func(*buffer, pos) pos) {
	h := e.head()
	p := m(e.b, h)
	if !e.mode.pastEnd() && p.col > 0 && p.col == e.b.lineLen(p.line) {
		p = m(e.b, p)
	}
	e.point(p)
	if e.head() == h {
		e.halt("")
	}
}

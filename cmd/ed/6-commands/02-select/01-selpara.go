// selPara is }, which steps fwd, and {, which steps back, to where m lands. It
// starts at the cursor, or on the next line where the cursor is at that end of
// its own, so } } is the second paragraph and none of the first. Whole lines
// that v grows stay whole (toLine).
func (e *editor) selPara(step, m func(*buffer, pos) pos) {
	to, ok := e.lands(m)
	if !ok {
		return
	}
	if e.ext {
		e.toLine(to)
		return
	}
	from := e.head()
	if next := step(e.b, from); next.line != from.line {
		from = next
	}
	e.span(from, to)
}

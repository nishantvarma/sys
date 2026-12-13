// joinLines cuts the line break, the position at col == len, to pull the
// next line on.
func (e *editor) joinLines() {
	l := e.head().line
	if l >= e.b.last() {
		return
	}
	e.b.snapshot(e.caret)
	end := pos{l, e.b.lineLen(l)}
	e.b.cut(end, end)
	e.place(end)
}

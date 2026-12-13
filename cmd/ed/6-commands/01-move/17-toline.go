// toLine is point, for a motion from line to line: whole lines that v or shift
// grows stay whole lines, up as well as down.
func (e *editor) toLine(p pos) {
	if !e.ext || !e.whole() {
		e.point(p)
		return
	}
	e.selectLines(e.caret.anchor.line, e.b.clamp(p, true).line)
}

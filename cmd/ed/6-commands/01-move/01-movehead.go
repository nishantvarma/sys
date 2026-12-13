// moveHead moves the head dl lines and dc columns. Whole lines are carried
// instead (carry), unless v or shift is on. A caret is never carried, not
// even on a blank line, so j still walks it through blank lines. Nor is a
// selection in insert, which an arrow trades for a caret.
func (e *editor) moveHead(dl, dc int) {
	if !e.ext && e.mode == e.nor && e.caret.anchor != e.caret.head &&
		e.whole() {
		e.carry(dl)
		return
	}
	h := e.head()
	e.point(pos{h.line + dl, h.col + dc})
}

// moveHead moves the head dl lines and dc columns. Whole lines are carried
// instead (carry), unless v or shift is on. A caret is never carried, so j
// still walks it through blank lines. Nor is a selection in insert, which an
// arrow trades for a caret.
func (e *editor) moveHead(dl, dc int) {
	h := e.head()
	if e.whole() && !e.ext {
		e.carry(dl)
	} else {
		e.toLine(pos{h.line + dl, h.col + dc})
	}
	if e.head().line == h.line {
		e.halt("")
	}
}

// lineHere is a triple click: the cursor's line, whole. The cursor is on its
// first letter, for the end of a long line is out of sight, and what shows
// would go there from under the hand.
func (e *editor) lineHere() {
	l := e.head().line
	e.caret = taken(lineEnd(e.b, pos{l, 0}), pos{l, 0})
}

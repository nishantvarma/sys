// moveHead moves the head dl lines, aiming at goal, which it keeps: point
// would narrow it to the column a short line clamped to. Whole lines are
// carried instead (carry), unless v or shift is on. A caret is never carried,
// so j still walks it through blank lines. Nor is a selection in insert, which
// an arrow trades for a caret.
func (e *editor) moveHead(dl int) {
	from, goal := e.head().line, e.goal
	if e.whole() && !e.ext {
		e.carry(dl)
	} else {
		e.toLine(pos{from + dl, goal})
	}
	e.goal = goal
	if e.head().line == from {
		e.halt("")
	}
}

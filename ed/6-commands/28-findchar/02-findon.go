// findOn selects from the cursor to (till) or through (!till) the found
// rune's next occurrence on the line past from, forward or backward. No
// match leaves the selection untouched. A set ext keeps the standing
// anchor.
func (e *editor) findOn(from pos, forward, till bool) {
	found, hit := findOnLine(e.b, from, e.found.r, forward)
	if !hit {
		return
	}
	if till {
		if forward {
			found.col--
		} else {
			found.col++
		}
	}
	if !e.ext {
		e.caret.anchor = e.head()
	}
	e.caret.head = e.b.clamp(found, false)
	e.goal = e.caret.head.col
}

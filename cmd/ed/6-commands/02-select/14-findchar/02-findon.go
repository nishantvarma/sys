// findOn selects from the cursor through the next e.found.r past from on
// the line, or only up to it with till. No match leaves the selection as
// it is.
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

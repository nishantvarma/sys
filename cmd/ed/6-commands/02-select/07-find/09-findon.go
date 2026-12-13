// findOn selects from the cursor through the next e.found.r past from on
// the line, or only up to it with till. No match leaves the selection as
// it is, and ends a replay.
func (e *editor) findOn(from pos, forward, till bool) {
	found, hit := findOnLine(e.b, from, e.found.r, forward)
	if !hit {
		e.halt("not found: " + string(e.found.r))
		return
	}
	if till {
		if forward {
			found.col--
		} else {
			found.col++
		}
	}
	e.span(e.head(), found)
}

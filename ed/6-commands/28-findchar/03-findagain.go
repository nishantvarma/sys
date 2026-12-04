// findAgain is ; and ,: the last f t F T again, ; its way and , the
// other. A till looks from a rune on, or it would stop where it stands.
func (e *editor) findAgain(back bool) {
	if e.found.r == 0 {
		e.msg = "no previous find"
		return
	}
	forward, from := e.found.forward != back, e.head()
	if e.found.till && forward {
		from.col++
	} else if e.found.till {
		from.col--
	}
	e.findOn(from, forward, e.found.till)
}

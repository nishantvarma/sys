// mapSel replaces every rune r the selection covers with f(r), line
// breaks untouched, as one change. The selection stays.
func (e *editor) mapSel(f func(rune) rune) {
	a, c := e.rng()
	e.owed = true
	for l := a.line; l <= c.line; l++ {
		lo, hi, _ := e.b.held(l, a, c)
		if lo == hi {
			continue // no rune here to change
		}
		e.pay()
		e.b.mapLine(l, func(ln []rune) []rune {
			for i := lo; i < hi; i++ {
				ln[i] = f(ln[i])
			}
			return ln
		})
	}
	e.owed = false
}

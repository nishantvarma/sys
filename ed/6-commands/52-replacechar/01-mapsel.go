// mapSel puts f(r) in place of every rune r the selection covers, line
// breaks untouched, as one change. The selection stays: its text is
// still there.
func (e *editor) mapSel(f func(rune) rune) {
	a, c := e.rng()
	e.b.snapshot(e.caret)
	for l := a.line; l <= c.line; l++ {
		lo, hi := 0, e.b.lineLen(l)
		if l == a.line {
			lo = a.col
		}
		if l == c.line {
			hi = min(c.col+1, hi)
		}
		e.b.mapLine(l, func(ln []rune) []rune {
			for i := lo; i < hi; i++ {
				ln[i] = f(ln[i])
			}
			return ln
		})
	}
}

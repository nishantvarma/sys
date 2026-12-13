// shift changes each line the selection touches by f, which puts runes at its
// start or takes some off, as one change, and slides the selection with the
// text. A line that f leaves as long as it was is none.
func (e *editor) shift(f func([]rune) []rune) {
	a, c := e.rng()
	e.owed = true
	for l := a.line; l <= c.line; l++ {
		d := len(f(e.b.line(l))) - e.b.lineLen(l)
		if d == 0 {
			continue
		}
		e.pay()
		e.b.mapLine(l, f)
		e.slide(l, d)
	}
	e.owed = false
}

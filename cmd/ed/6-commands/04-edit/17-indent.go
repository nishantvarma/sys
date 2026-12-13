// indent puts one step of the text's own indent before every non-empty line
// the selection touches. The selection follows its text, so > > indents twice.
func (e *editor) indent() {
	a, c := e.rng()
	in := e.b.indent()
	e.owed = true
	for l := a.line; l <= c.line; l++ {
		if e.b.lineLen(l) == 0 {
			continue
		}
		e.pay()
		e.b.mapLine(l, func(ln []rune) []rune {
			return append(slices.Clone(in), ln...)
		})
		e.follow(l, len(in))
	}
	e.owed = false
}

// indent puts one step of the text's own indent before every non-empty line
// the selection touches. The selection follows its text, so > > indents twice.
func (e *editor) indent() {
	in := e.b.indent()
	e.shift(func(ln []rune) []rune {
		if len(ln) == 0 {
			return ln
		}
		return slices.Concat(in, ln)
	})
}

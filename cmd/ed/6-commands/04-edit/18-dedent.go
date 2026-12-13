// dedent takes one step of indent, a tab or up to as many spaces as the text
// indents by, from every line the selection touches, and the selection
// follows, as in indent.
func (e *editor) dedent() {
	a, c := e.rng()
	in := len(e.b.indent())
	e.owed = true
	for l := a.line; l <= c.line; l++ {
		ln := e.b.line(l)
		n := min(spaces(ln), in)
		if len(ln) > 0 && ln[0] == '\t' {
			n = 1
		}
		if n == 0 {
			continue
		}
		e.pay()
		e.b.mapLine(l, func(ln []rune) []rune { return ln[n:] })
		e.follow(l, -n)
	}
	e.owed = false
}

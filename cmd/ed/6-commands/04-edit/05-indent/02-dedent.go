// dedent takes one step of indent, a tab or up to as many spaces as the text
// indents by, from every line the selection touches, and the selection
// follows, as in indent.
func (e *editor) dedent() {
	in := len(e.b.indent())
	e.shift(func(ln []rune) []rune {
		if len(ln) > 0 && ln[0] == '\t' {
			return ln[1:]
		}
		return ln[min(spaces(ln), in):]
	})
}

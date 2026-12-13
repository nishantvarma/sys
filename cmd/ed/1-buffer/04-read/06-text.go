// text returns the inclusive range [a, c], with '\n' for each line break held.
func (b *buffer) text(a, c pos) []rune {
	a, c = order(a, c)
	var out []rune
	for l := a.line; l <= c.line; l++ {
		lo, hi, broken := b.held(l, a, c)
		out = append(out, b.lines[l][lo:hi]...)
		if broken {
			out = append(out, '\n')
		}
	}
	return out
}

// cut deletes the inclusive range [a, c] and returns it. An end column at
// line length takes the line break, so the next line joins on; at the
// buffer's end an emptied line is dropped, as dd does.
func (b *buffer) cut(a, c pos) []rune {
	a, c = order(a, c)
	gone := b.text(a, c)
	first, last, next := b.line(a.line), b.line(c.line), c.line+1
	left := slices.Clone(first[:min(a.col, len(first))])
	switch {
	case c.col < len(last):
		left = append(left, last[c.col+1:]...)
	case next < b.rows():
		left = append(left, b.line(next)...)
		next++
	case len(left) == 0 && a.line > 0:
		b.replace(a.line, next, nil)
		return gone
	}
	b.replace(a.line, next, [][]rune{left})
	return gone
}

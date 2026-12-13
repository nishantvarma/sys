// held is what of line l the inclusive range [a, c], which touches it, holds:
// its runes from lo to hi, exclusive, and whether its break, which is the
// column at the line's length.
func (b *buffer) held(l int, a, c pos) (lo, hi int, broken bool) {
	n := b.lineLen(l)
	lo, hi, broken = 0, n, true
	if l == a.line {
		lo = min(a.col, n)
	}
	if l == c.line {
		hi, broken = min(c.col+1, n), c.col >= n
	}
	return lo, hi, broken
}

// replace puts rows in place of lines lo to hi, exclusive: every edit is made
// of it. The rows must be new, never history's.
func (b *buffer) replace(lo, hi int, rows [][]rune) {
	b.lines = slices.Replace(b.lines, lo, hi, rows...)
	b.dirty = true
}

// replace puts rows in place of lines lo to hi, hi not among them: a
// reflow's new lines for its old. The rows are new, never history's, as
// every line put in is.
func (b *buffer) replace(lo, hi int, rows [][]rune) {
	b.lines = slices.Replace(b.lines, lo, hi, rows...)
	b.dirty = true
}

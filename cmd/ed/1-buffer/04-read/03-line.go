// line returns row i, read-only: history shares the slice. Change a line
// through mapLine.
func (b *buffer) line(i int) []rune { return b.lines[i] }

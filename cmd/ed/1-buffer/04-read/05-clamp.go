// clamp keeps p inside the buffer. past allows col == line length, the
// insertion point after the last rune; normal mode passes false.
func (b *buffer) clamp(p pos, past bool) pos {
	p.line = max(0, min(p.line, b.last()))
	n := b.lineLen(p.line)
	if !past && n > 0 {
		n--
	}
	p.col = max(0, min(p.col, n))
	return p
}

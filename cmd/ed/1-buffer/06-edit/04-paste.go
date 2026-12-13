// paste inserts text, which may hold '\n', at p and returns the end.
func (b *buffer) paste(p pos, text []rune) pos {
	ln, rows := b.line(p.line), splitRunes(text)
	last := len(rows) - 1
	rows[0] = slices.Concat(ln[:p.col], rows[0])
	end := pos{p.line + last, len(rows[last])}
	rows[last] = append(rows[last], ln[p.col:]...)
	b.replace(p.line, p.line+1, rows)
	return end
}

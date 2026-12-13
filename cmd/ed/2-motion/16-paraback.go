func paraBack(b *buffer, p pos) pos {
	l := p.line
	for l > 0 && b.lineLen(l) == 0 {
		l--
	}
	for l > 0 && b.lineLen(l) != 0 {
		l--
	}
	return pos{l, 0}
}

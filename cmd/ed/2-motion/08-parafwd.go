// paraFwd and paraBack move past any blank lines, then past the text
// beyond them, to the start of the next blank line that way. With none
// further on they stop at the last or first line. A blank line is an empty
// one, not one of spaces.
func paraFwd(b *buffer, p pos) pos {
	l := p.line
	for l < b.last() && b.lineLen(l) == 0 {
		l++
	}
	for l < b.last() && b.lineLen(l) != 0 {
		l++
	}
	return pos{l, 0}
}

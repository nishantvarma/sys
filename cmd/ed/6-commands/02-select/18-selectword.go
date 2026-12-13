// selectWord is e, which steps fwd, and b, which steps back, to where m lands,
// the end of a word that way. It starts at the cursor, or a step on where the
// cursor is at that end of its own word, so e e is the second word and none of
// the first. No break is taken: a word on another line is, from that line's
// near end.
func (e *editor) selectWord(step, m func(*buffer, pos) pos) {
	to, ok := e.lands(m)
	if !ok {
		return
	}
	b, from := e.b, e.head()
	c, next := classAt(b, from), step(b, from)
	if c != tty.Blank && c != classAt(b, next) {
		from = next
	}
	for from.line != to.line || from.col == b.lineLen(from.line) {
		from = step(b, from)
	}
	e.span(from, to)
}

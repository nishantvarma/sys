// wordAfter is where ctrl and right take p: on along its line by a word,
// and from the line's end across its break, to the next line's start.
func wordAfter(b *buffer, p pos) pos {
	if c := tty.Word(b.line(p.line), p.col, false); c > p.col {
		return pos{p.line, c}
	}
	return fwd(b, p)
}

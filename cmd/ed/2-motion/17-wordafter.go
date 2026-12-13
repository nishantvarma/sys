// wordAfter is where ctrl-right takes p: a word on along its line, or
// from the line's end to the start of the next line.
func wordAfter(b *buffer, p pos) pos {
	if c := tty.Word(b.line(p.line), p.col, false); c > p.col {
		return pos{p.line, c}
	}
	return fwd(b, p)
}

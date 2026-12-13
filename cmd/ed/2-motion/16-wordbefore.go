// wordBefore is where ctrl-left takes p: a word back along its line, or
// from the line's start to the end of the line above.
func wordBefore(b *buffer, p pos) pos {
	if c := tty.Word(b.line(p.line), p.col, true); c < p.col {
		return pos{p.line, c}
	}
	return back(b, p)
}

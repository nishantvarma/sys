// wordBefore is where ctrl and left take p, as a plain editor's do: back
// along its line by a word (tty.Word), and from the line's start across
// the break before it, to the end of the line above.
func wordBefore(b *buffer, p pos) pos {
	if c := tty.Word(b.line(p.line), p.col, true); c < p.col {
		return pos{p.line, c}
	}
	return back(b, p)
}

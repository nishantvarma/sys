// wordSpace lands on the last of the blanks after p's word, or on the word's
// end where none follow. It keeps to p's line and off its break.
func wordSpace(b *buffer, p pos) pos {
	c := tty.Word(b.line(p.line), p.col, false)
	return pos{p.line, max(p.col, c-1)}
}

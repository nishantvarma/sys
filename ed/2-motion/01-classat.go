// classAt is the rune at p's class to a word, as every text in sys has it
// (tty.Class): a line's end, its break, is a blank, and so is a place off
// the text.
func classAt(b *buffer, p pos) int {
	r, ok := runeAt(b, p)
	if !ok {
		return tty.Blank
	}
	return tty.Class(r)
}

// classAt is tty.Class of the rune at p. A line break is a blank, and so
// is a place off the text.
func classAt(b *buffer, p pos) int {
	r, ok := runeAt(b, p)
	if !ok {
		return tty.Blank
	}
	return tty.Class(r)
}

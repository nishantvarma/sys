// toWord takes p by hop, wordAfter or wordBefore, to the start of a word, over
// blanks and line breaks, or leaves it where no word is left that way.
func toWord(b *buffer, p pos, hop func(*buffer, pos) pos) pos {
	n := hop(b, p)
	for classAt(b, n) == tty.Blank {
		next := hop(b, n)
		if next == n {
			return p
		}
		n = next
	}
	return n
}

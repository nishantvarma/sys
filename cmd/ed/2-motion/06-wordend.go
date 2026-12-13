// wordEnd lands on the end of the current or next word, or stays where none
// is left.
func wordEnd(b *buffer, p pos) pos {
	n := fwd(b, p)
	if classAt(b, n) == tty.Blank {
		n = wordFwd(b, n)
	}
	c := classAt(b, n)
	if c == tty.Blank {
		return p
	}
	for classAt(b, fwd(b, n)) == c {
		n = fwd(b, n)
	}
	return n
}

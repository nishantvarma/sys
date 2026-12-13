// wordAt is the word at p, a run of one class, and none on a blank.
func wordAt(b *buffer, p pos) (sel, bool) {
	c, a, z := classAt(b, p), p, p
	if c == tty.Blank {
		return sel{}, false
	}
	for a.col > 0 && classAt(b, back(b, a)) == c {
		a = back(b, a)
	}
	for classAt(b, fwd(b, z)) == c {
		z = fwd(b, z)
	}
	return taken(a, z), true
}

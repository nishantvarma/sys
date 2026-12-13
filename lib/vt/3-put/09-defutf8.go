// defutf8 is ESC % and its letter, st's tdefutf8: G turns UTF-8 on, @
// off.
func (t *Term) defutf8(r rune) {
	switch r {
	case 'G':
		t.mode |= modeutf8
	case '@':
		t.mode &^= modeutf8
	}
}

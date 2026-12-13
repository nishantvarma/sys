// runes is s as the buffer holds it. A byte that is no UTF-8 becomes a rune of
// its own, 0xDC00 and the byte, which no UTF-8 spells, so a save writes the
// byte back (raw). It draws as \ufffd, as Go spells such a rune.
func runes(s string) []rune {
	var out []rune
	for len(s) > 0 {
		r, n := utf8.DecodeRuneInString(s)
		if r == utf8.RuneError && n == 1 {
			r = 0xDC00 | rune(s[0])
		}
		out = append(out, r)
		s = s[n:]
	}
	return out
}

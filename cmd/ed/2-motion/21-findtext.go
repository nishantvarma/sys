// findText scans from p for the literal pat, wrapping around the buffer.
// With word set it passes by what is part of a longer word (isWord). ok is
// false if pat is empty or not found.
func findText(b *buffer, p pos, pat string, word, forward bool) (a, c pos,
	ok bool) {
	want, n := runes(pat), b.rows()
	if len(want) == 0 {
		return p, p, false
	}
	for i := range n + 1 {
		l := (p.line + i) % n
		if !forward {
			l = (p.line - i + n) % n
		}
		ln := b.line(l)
		lo, hi := 0, len(ln)
		if i == 0 && forward {
			lo = p.col + 1
		} else if i == 0 {
			hi = p.col
		}
		for {
			col := indexRunes(ln, want, lo, hi, forward)
			if col < 0 {
				break
			}
			a, c = pos{l, col}, pos{l, col + len(want) - 1}
			if !word || isWord(b, a, c) {
				return a, c, true
			}
			if forward {
				lo = col + 1
			} else {
				hi = c.col
			}
		}
	}
	return p, p, false
}

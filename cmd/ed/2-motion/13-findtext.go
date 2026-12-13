// findText scans from p for the literal pat, wrapping around the buffer.
// With word set it passes by what is part of a longer word (isWord). ok is
// false if pat is empty or not found.
func findText(b *buffer, p pos, pat string, word, forward bool) (a, c pos,
	ok bool) {
	patR := runes(pat)
	if len(patR) == 0 {
		return p, p, false
	}
	n := b.rows()
	for i := 0; i <= n; i++ {
		l := p.line + i
		if !forward {
			l = p.line - i
		}
		l = ((l % n) + n) % n
		ln := b.line(l)
		lo, hi := 0, len(ln)
		if i == 0 {
			if forward {
				lo = p.col + 1
			} else {
				hi = p.col
			}
		}
		for {
			col := -1
			if forward {
				col = indexRunes(ln, patR, lo, hi)
			} else {
				col = lastIndexRunes(ln, patR, lo, hi)
			}
			if col < 0 {
				break
			}
			a, c = pos{l, col}, pos{l, col + len(patR) - 1}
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

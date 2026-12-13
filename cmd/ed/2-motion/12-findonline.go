// findOnLine scans p's line from just past p for r.
func findOnLine(b *buffer, p pos, r rune, forward bool) (pos, bool) {
	ln := b.line(p.line)
	if forward {
		for c := p.col + 1; c < len(ln); c++ {
			if ln[c] == r {
				return pos{p.line, c}, true
			}
		}
		return p, false
	}
	for c := p.col - 1; c >= 0; c-- {
		if ln[c] == r {
			return pos{p.line, c}, true
		}
	}
	return p, false
}

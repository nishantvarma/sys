// findOnLine scans p's line from just past p for r.
func findOnLine(b *buffer, p pos, r rune, forward bool) (pos, bool) {
	ln := b.line(p.line)
	lo, hi := p.col+1, len(ln)
	if !forward {
		lo, hi = 0, p.col
	}
	c := indexRunes(ln, []rune{r}, lo, hi, forward)
	return pos{p.line, c}, c >= 0
}

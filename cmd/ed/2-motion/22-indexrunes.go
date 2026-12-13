// indexRunes is where pat is in ln[lo:hi], nearest lo, or nearest hi where
// forward is not set, or -1.
func indexRunes(ln, pat []rune, lo, hi int, forward bool) int {
	i, step := lo, 1
	if !forward {
		i, step = hi-len(pat), -1
	}
	for ; lo <= i && i+len(pat) <= hi; i += step {
		if slices.Equal(ln[i:i+len(pat)], pat) {
			return i
		}
	}
	return -1
}

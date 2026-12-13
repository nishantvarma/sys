// indexRunes and lastIndexRunes find pat within ln[lo:hi], nearest lo or
// nearest hi, or return -1.
func indexRunes(ln, pat []rune, lo, hi int) int {
	for i := lo; i+len(pat) <= hi; i++ {
		if slices.Equal(ln[i:i+len(pat)], pat) {
			return i
		}
	}
	return -1
}

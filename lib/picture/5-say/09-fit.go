// fit makes room for what the messages say: a word beside a line near an
// edge would run past the picture, and be cut there. Past the left edge
// the whole picture moves right; past the right, it widens.
func (f *Picture) fit() {
	left, right := 0, f.w
	for _, m := range f.arrows {
		x0, n := m.span()
		if n == 0 {
			continue
		}
		left, right = min(left, x0), max(right, x0+n+1)
	}
	if left < 0 {
		f.shift(-left)
		right -= left
	}
	f.w = max(f.w, right)
}

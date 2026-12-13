// inward is the place beside p by step, in the pair p is one of, or where the
// rest of p's line that way is blank, the place past it.
func inward(b *buffer, p pos, step func(*buffer, pos) pos) pos {
	in := step(b, p)
	for q := in; ; q = step(b, q) {
		if q.line != p.line {
			return q
		}
		if classAt(b, q) != tty.Blank {
			return in
		}
	}
}

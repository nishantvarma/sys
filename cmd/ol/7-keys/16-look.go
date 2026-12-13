// look shows the row's object in the lens called way, as the shell's word
// does: in its tab in a frame, and in place outside one, as Tab does.
func look(way string) func(l *lensing, ev outline.Key) string {
	return func(l *lensing, _ outline.Key) string {
		l.mean(l.object())
		if l.framed {
			l.tab(way)
			return ""
		}
		if _, i, ok := lensNamed(way); ok && i != l.lens {
			l.last, l.lens, l.fixed = l.lens, i, false
		}
		return ""
	}
}

// look shows the row's object in the lens called way, as the shell's word
// does: on a desk in the name for it, and else in place, as Tab does.
func look(way string) func(l *lensing, ev tree.Key) string {
	return func(l *lensing, _ tree.Key) string {
		l.mean(l.object())
		if l.name != "" {
			tree.Start(state.Fr(l.name, "go", way))
		} else if i := lensNamed(way); i != l.lens {
			l.turnTo(i)
		}
		return ""
	}
}

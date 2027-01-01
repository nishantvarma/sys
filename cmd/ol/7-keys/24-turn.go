// turn is Tab: to the lens before, else the next. A fixed lens shows what its
// group showed before instead, and off a desk nothing was.
func (l *lensing) turn(tree.Key) string {
	switch {
	case !l.fixed && l.last < 0:
		l.turnTo((l.lens + 1) % len(lenses))
	case !l.fixed:
		l.turnTo(l.last)
	case l.name == "":
		return "only on a desk"
	default:
		tree.Start(state.Fr(l.name, "show", "-"))
	}
	return ""
}

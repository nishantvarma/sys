// turn is Tab: to the lens before, else the next. A fixed lens turns the
// frame's tabs instead (tab), and outside a frame has none.
func (l *lensing) turn(outline.Key) string {
	switch {
	case !l.fixed && l.last < 0:
		l.turnTo((l.lens + 1) % len(lenses))
	case !l.fixed:
		l.turnTo(l.last)
	case !l.framed:
		return "no tabs outside a frame"
	default:
		l.tab("last")
	}
	return ""
}

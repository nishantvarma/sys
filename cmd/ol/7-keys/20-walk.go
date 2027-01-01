// walk makes this the next of these, the one before, or what it was
// (state.Walk), and the lens goes there as it follows it.
func walk(way string) func(l *lensing, ev tree.Key) string {
	return func(l *lensing, _ tree.Key) string {
		if !l.follows {
			return "the lens was given its thing, and stays on it"
		}
		return why(state.Walk(way))
	}
}

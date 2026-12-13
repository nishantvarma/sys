// walk makes this the next of these, the one before, or what it was
// (state.Walk), and fm goes to its row as it follows it.
func walk(way string) func(*fm) {
	return func(m *fm) {
		if !m.follows {
			m.flash("fm was given its folder, and stays there")
			return
		}
		if err := state.Walk(way); err != nil {
			m.flash(err.Error())
		}
	}
}

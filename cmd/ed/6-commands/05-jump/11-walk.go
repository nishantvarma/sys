// walk goes along these, the rows chosen or the hits of a search: this becomes
// the next, the one before, or what it was (state.Walk), and ed goes there as
// it follows it. While something is unsaved ed could not follow, so nothing
// moves.
func (e *editor) walk(way string) {
	switch {
	case e.curf == "":
		e.msg = "ed was given its file, and stays on it"
	case e.b.dirty:
		e.msg = "unsaved: save first"
	default:
		if err := state.Walk(way); err != nil {
			e.msg = err.Error()
		}
	}
}

// quit goes back to fm, where ed is on a desk that has one, and else ends ed.
// An unsaved buffer asks first (tree.Sure): whether to discard the changes,
// or on a desk to leave them unsaved, for ed stays there, and goes to no other
// file till they are saved (follow).
func (e *editor) quit() {
	question := "discard the changes"
	if e.name != "" {
		question = "leave it unsaved"
	}
	if e.b.dirty && !tree.Sure(e.ui, question) {
		return
	}
	e.done = e.name == "" ||
		state.Fr(e.name, "go", "fm").Run() != nil && !e.b.dirty
}

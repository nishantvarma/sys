// quit ends ed, or in a frame's slot, where ed stays, goes back to fm. An
// unsaved buffer asks first (outline.Sure): whether to discard the changes,
// or in a frame to leave them unsaved, for ed goes to no other file till they
// are saved (chase).
func (e *editor) quit() {
	question, framed := "discard the changes", e.unsaved != ""
	if framed {
		question = "leave it unsaved"
	}
	if e.b.dirty && !outline.Sure(e.ui, question) {
		return
	}
	if framed {
		e.turn("fm")
		return
	}
	e.done = true
}

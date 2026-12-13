// quit ends ed; an unsaved buffer takes a second q, which discards it. In a
// frame's slot ed stays, and q goes back to fm; an unsaved buffer takes a
// second q there too, which leaves it as it is, for ed goes to no other file
// till it is saved (chase).
func (e *editor) quit() {
	framed := e.unsaved != ""
	if e.b.dirty && !e.armed {
		e.armed = true
		e.msg = "modified — q again to discard"
		if framed {
			e.msg = "unsaved — s saves, q again leaves it unsaved"
		}
		return
	}
	if framed {
		e.armed = false
		e.turn("fm")
		return
	}
	e.done = true
}

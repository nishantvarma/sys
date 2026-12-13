// keep closes typed once normal mode is idle again, with no insert under
// way and no count pending, and keeps it as the change . types if those
// keys took a snapshot. Mostly that is one key; a verb that enters insert
// runs on through esc, and a count goes with the key it repeats. A motion
// never displaces the change, nor does . itself, which only queues keys.
// An insert with a drag or an undo in it is not kept, as its keys alone
// would not make it again.
func (e *editor) keep() {
	if e.mode != e.nor || e.count > 0 {
		return
	}
	if e.b.edits != e.seen && !e.unkept {
		e.again = e.typed
	}
	e.typed, e.seen, e.unkept = nil, e.b.edits, false
}

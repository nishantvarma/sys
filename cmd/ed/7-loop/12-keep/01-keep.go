// keep closes typed once normal mode is idle again, with no insert under
// way and no count pending, and keeps it as the change . types if those
// keys took a snapshot. Mostly that is one key; a verb that enters insert
// runs on through esc, and a count goes with the key it repeats. A motion
// never displaces the change, nor does . itself, which only queues keys.
// An insert with a drag or an undo in it is not kept, as its keys alone
// would not make it again. d keeps the noun it was said of too, and c a match:
// c leaves the cursor on what it typed, and only a search goes on from there.
// Between Q and Q nothing is closed, so all of it is one change, and the two
// stay in it, for a replay to be one again (record).
func (e *editor) keep() {
	if e.mode != normal || e.count > 0 || e.recording {
		return
	}
	if e.b.edits != e.seen && !e.unkept {
		e.again, e.on = e.typed, nil
		verb, found := verbOf(e.typed), strings.ToLower(verbOf(e.noun))
		if verb == "d" || verb == "c" && found == "n" {
			e.on = e.noun
		}
	}
	e.learn()
	e.typed, e.seen, e.unkept = nil, e.b.edits, false
}

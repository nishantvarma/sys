// undo and redo step through history. In insert they leave the insert
// owing a snapshot, its own being spent, and make it one . cannot type
// again.
func (e *editor) undo() {
	if c, ok := e.b.restore(e.kept()); ok {
		e.recall(c)
	} else {
		e.msg = "nothing to undo"
	}
	if e.mode == e.ins {
		e.owed, e.unkept = true, true
	}
}

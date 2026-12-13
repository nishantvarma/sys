// travel is undo and redo: a step through history. In insert it leaves the
// insert owing a snapshot, its own being spent, and makes it one . cannot type
// again.
func (e *editor) travel(step func(sel) (sel, bool), word string) {
	if c, ok := step(e.kept()); ok {
		e.recall(c)
	} else {
		e.msg = "nothing to " + word
	}
	if e.mode == insert {
		e.owed, e.unkept = true, true
	}
}

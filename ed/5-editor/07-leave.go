// leave keeps the selection for ' to bring back, as a jump takes the cursor
// away from it or a selection is let go: one kept, the last.
func (e *editor) leave() { e.before = e.caret }

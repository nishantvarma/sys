// leave keeps the selection for ' when a jump takes the cursor away or it
// is let go. Only the last is kept.
func (e *editor) leave() { e.before = e.caret }

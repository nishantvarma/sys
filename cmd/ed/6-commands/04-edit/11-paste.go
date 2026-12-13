// paste inserts the register after the cursor, and P before it; either
// replaces a selection instead.
func (e *editor) paste() { e.pasteDir(false) }

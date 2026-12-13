// snapshot keeps the text for undo, with the selection an edit is about to
// work on, and pays what an insert owes (pay).
func (e *editor) snapshot() {
	e.b.snapshot(e.kept())
	e.owed = false
}

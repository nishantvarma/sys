// pay takes the snapshot an insert owes (begun by i, a or A, or gone back
// in by undo or redo), or a verb that may find nothing to change, such as <,
// at its first edit, so what changes nothing leaves no undo behind.
func (e *editor) pay() {
	if e.owed {
		e.b.snapshot(e.kept())
		e.owed = false
	}
}

// startInsert enters insert at p. The caller has taken the snapshot, or
// leaves it owed (insertAt).
func (e *editor) startInsert(p pos) {
	e.mode = insert
	e.place(p)
}

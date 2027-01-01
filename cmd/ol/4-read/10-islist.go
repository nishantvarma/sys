// isList is whether a note is a list of sys's own, marks or these (list).
func isList(note string) bool {
	return note == state.Path("marks", "") ||
		filepath.Dir(note) == state.Path("these", "")
}

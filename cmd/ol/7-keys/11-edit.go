// edit is e: ed on the row's line, in the lens's place on a desk, as fm's e
// edits its row (`sh/e`).
func (l *lensing) edit(tree.Key) string {
	note, line, ok := tree.Note(l.edits())
	if !ok {
		return "no text to edit here"
	}
	if line > 0 {
		note = tree.At(note, line)
	}
	if err := tree.Start(exec.Command("e", note)); err != nil {
		return "e: " + err.Error()
	}
	return ""
}

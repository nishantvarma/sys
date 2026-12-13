// edit is e: ed on the row's line, in the lens's place in a frame, as fm's e
// edits its row (`sh/e`).
func (l *lensing) edit(outline.Key) string {
	note, line, ok := outline.Note(l.edits())
	if !ok {
		return "no text to edit here"
	}
	if line > 0 {
		note = outline.At(note, line)
	}
	if err := outline.Start(exec.Command("e", note)); err != nil {
		return "e: " + err.Error()
	}
	return ""
}

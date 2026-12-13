// selectRow is c: the row is this, though a move to it did not say so, as in
// the history, or in a folder, where fm picks (reach).
func (l *lensing) selectRow(outline.Key) string {
	at := l.object()
	l.mean(at)
	return "this: " + nameOf(at)
}

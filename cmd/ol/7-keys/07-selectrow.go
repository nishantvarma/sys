// selectRow is c: the row is this, though a move to it did not say so, as in
// hist, or in a folder, where fm picks (reach).
func (l *lensing) selectRow(tree.Key) string {
	at := l.object()
	l.mean(at)
	return "this: " + nameOf(at)
}

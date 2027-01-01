// mark is m: the row's object is kept in marks (`sh/m`).
func (l *lensing) mark(tree.Key) string {
	at := l.object()
	if err := tree.Start(exec.Command("m", at)); err != nil {
		return "m: " + err.Error()
	}
	return "marked " + nameOf(at)
}

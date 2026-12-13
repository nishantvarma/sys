// mark is m: the row's object is kept in marks (`sh/m`).
func (l *lensing) mark(outline.Key) string {
	at := l.object()
	if err := outline.Start(exec.Command("m", at)); err != nil {
		return "m: " + err.Error()
	}
	return "marked " + nameOf(at)
}

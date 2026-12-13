// copy is y: the address of the row's object goes on the clipboard.
func (l *lensing) copy(outline.Key) string {
	at := l.object()
	if err := l.ui.Copy(tty.Clipboard, at); err != nil {
		return err.Error()
	}
	return "copied " + nameOf(at)
}

// stream is ol with its view at the other end of its stdin and stdout, for a
// host that draws it where it likes, as fm's is (`cmd/fm/5-run/02-stream.go`).
// It starts without the eye, until the host's focus key gives it.
func (l *lensing) stream() error {
	l.ui, l.on = outline.Stream(os.Stdin, os.Stdout), false
	return l.loop()
}

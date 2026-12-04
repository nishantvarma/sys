// help shows the lens's keys (lensKeys), as fm and ed show theirs: on
// the terminal by tty.Help, and off it, in a window or down a pipe, as
// nodes its view lays out (outline.Help). The screen was the help's, so
// the lens draws again after it.
func (l *lensing) help(ui outline.View, t *tty.Term) {
	if t == nil {
		outline.Help(ui, "lens — keys", lensKeys)
	} else {
		tty.Help(t, "lens — keys", lensKeys)
	}
	l.drew = ""
}

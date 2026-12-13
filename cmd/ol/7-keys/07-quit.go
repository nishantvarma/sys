// quit is q: done here. In a frame fm takes the eye, for the lens is a tab
// that stays; outside one the lens ends.
func (l *lensing) quit(outline.Key) string {
	if l.framed {
		l.tab("fm")
		return ""
	}
	l.done = true
	return ""
}

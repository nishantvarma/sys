// out is esc, and left with no part left to show less or go out to, which
// the view hands on (`lib/view/2-tree/05-row/10-outermost.go`): out to fm, as
// q is. Outside a frame it does nothing, for a left too many is no wish to
// quit.
func (l *lensing) out(ev outline.Key) string {
	if !l.framed {
		return ""
	}
	return l.quit(ev)
}

// open is enter: on a commit git show runs in the panel (shown); else what the
// row names opens, the word a right click fell on first (opens).
func (l *lensing) open(ev outline.Key) string {
	if said, ok := shown(l); ok {
		return said
	}
	plumb(l.opens(ev.Text))
	return ""
}

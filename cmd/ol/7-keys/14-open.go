// open is enter: on a commit git show runs in a terminal (shown); else what
// the row names opens, the word a right click fell on first (opens).
func (l *lensing) open(ev tree.Key) string {
	if said, ok := shown(l); ok {
		return said
	}
	return plumb(l.opens(ev.Text))
}

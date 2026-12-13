// object is the address of what the row is of: its commit's, its place, or,
// where it names neither, the thing's that the lens shows. A commit's row in
// the history or the diff has its hash short, and c says it whole (addressed).
func (l *lensing) object() string {
	t := l.made.tree
	way, _, _ := part(t, l.cursor())
	n := len(way)
	if n == 0 || way[n-1].Kind != "commit" || way[n-1].ID == l.at {
		return l.here()
	}
	at := t.ID + ":" + way[n-1].ID
	return cmp.Or(addressed(at), at)
}

// in is right on a row with nothing under it, which the view hands on
// (`lib/view/2-tree/05-row/11-ends.go`): what o does there, but on a commit
// its diff, for that goes on inside.
func (l *lensing) in(ev tree.Key) string {
	way, _, _ := part(l.made.tree, l.cursor())
	if n := len(way); n > 0 && way[n-1].Kind == "commit" {
		return look("diff")(l, ev)
	}
	return l.bound(tree.Key{Name: "o"}).act(l, ev)
}

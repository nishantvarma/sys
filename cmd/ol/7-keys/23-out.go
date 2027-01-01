// out is esc, and left with no part left to show less or go out to, which the
// view hands on (`lib/view/2-tree/05-row/11-ends.go`): out to fm, as q
// is. With no fm it does nothing, for a left too many is no wish to quit.
func (l *lensing) out(tree.Key) string {
	if l.name != "" {
		tree.Start(state.Fr(l.name, "go", "fm"))
	}
	return ""
}

// quit is q: done here. It goes back to fm, where the lens is on a desk that
// has one, for there it stays, and else the lens ends.
func (l *lensing) quit(tree.Key) string {
	l.done = l.name == "" || state.Fr(l.name, "go", "fm").Run() != nil
	return ""
}

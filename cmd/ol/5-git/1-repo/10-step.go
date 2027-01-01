// step is a key that runs line in a terminal at the tree's root, the
// repository's top, as a git lens roots its tree there, changes or none.
func step(line string) func(l *lensing, ev tree.Key) string {
	return func(l *lensing, _ tree.Key) string {
		return why(opened(l.made.tree.ID, line))
	}
}

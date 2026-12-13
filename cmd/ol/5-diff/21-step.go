// step is a key that runs line in the panel at the tree's root, the
// repository's top, as a git lens roots its tree there, changes or none.
func step(line string) func(l *lensing, ev outline.Key) string {
	return func(l *lensing, _ outline.Key) string {
		if err := panel(l.made.tree.ID, line); err != nil {
			return err.Error()
		}
		return ""
	}
}

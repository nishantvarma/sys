// reapply undoes the last restore: redo.
func (b *buffer) reapply(c sel) (sel, bool) {
	return b.travel(&b.redo, &b.undo, c)
}

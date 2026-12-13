// reapply undoes the last restore: redo.
func (b *buffer) reapply(c sel) (sel, bool) {
	if len(b.redo) == 0 {
		return c, false
	}
	s := b.redo[len(b.redo)-1]
	b.undo = append(b.undo, snap{b.lines, c})
	b.redo = b.redo[:len(b.redo)-1]
	b.lines = s.lines
	b.dirty = true
	return s.caret, true
}

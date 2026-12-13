// restore steps back one state in history: undo.
func (b *buffer) restore(c sel) (sel, bool) {
	return b.travel(&b.undo, &b.redo, c)
}

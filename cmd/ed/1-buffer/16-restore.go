// restore steps back one state and returns its caret. c, the live caret,
// goes on the redo stack, so redo puts the cursor back where the edit left
// it.
func (b *buffer) restore(c sel) (sel, bool) {
	if len(b.undo) == 0 {
		return c, false
	}
	s := b.undo[len(b.undo)-1]
	b.redo = append(b.redo, snap{b.lines, c})
	b.undo = b.undo[:len(b.undo)-1]
	b.lines = s.lines
	b.dirty = sha256.Sum256(b.bytes()) != b.disk
	return s.caret, true
}

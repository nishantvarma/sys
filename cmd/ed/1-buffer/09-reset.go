// reset takes over src's lines for a reload. History keeps the lines it
// replaced, with caret c. A read is no edit: it takes no snapshot and
// leaves edits alone, so . repeats the last edit, never a read.
func (b *buffer) reset(src *buffer, c sel) {
	b.undo = append(b.undo, snap{b.lines, c})
	b.redo = nil
	b.lines = src.lines
	b.disk = src.disk
	b.bound = src.bound
	b.dirty = false
}

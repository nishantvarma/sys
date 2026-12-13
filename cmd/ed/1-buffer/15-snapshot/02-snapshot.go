// snapshot records the state an edit is about to leave. c is the caret
// from before the edit, so undo returns the cursor to where it was aimed.
//
// Only the spine is copied: untouched lines are shared with history. So a
// line's runes are never written in place, only replaced (mapLine).
func (b *buffer) snapshot(c sel) {
	b.undo = append(b.undo, snap{slices.Clone(b.lines), c})
	rows := 0
	for _, s := range b.undo {
		rows += len(s.lines)
	}
	for len(b.undo) > 1 &&
		(len(b.undo) > undoDepth || rows > undoRows) {
		rows -= len(b.undo[0].lines)
		// reslicing leaves the evicted spine reachable, never freed
		b.undo[0] = snap{}
		b.undo = b.undo[1:]
	}
	b.redo = nil // a new edit branches history
	b.edits++
}

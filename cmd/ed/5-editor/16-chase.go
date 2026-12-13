// chase follows cur, where ed was given no file, as in a frame's edit tab.
// When cur names another file, ed edits it from cur's line, unless its own
// file is unsaved: then ed is held, and says so as cur moves, until a save
// lets it go. A buffer with no file is never held, as no save could let it go.
// Within its own file the cursor goes to cur's line, and several lines are
// selected, whole (take). A file changed on disk is read again while nothing
// in ed is unsaved, so what p puts there is seen. When cur names nothing ed
// edits, such as a folder, a binary or a file gone, ed lets its file go for an
// empty buffer, so the tab never shows a file cur has left.
func (e *editor) chase() {
	if !e.b.dirty && e.b.stale() {
		e.reload()
	}
	at := state.Read(e.curf)
	moved := at != e.chased
	if at == "" || !moved && (!e.held || e.b.dirty) {
		return
	}
	e.chased = at
	path, line, ok := outline.Note(at)
	if ok && same(path, e.where()) {
		e.held = false
		if moved && line > 0 && line-1 != e.head().line {
			e.place(pos{line - 1, 0})
		}
		if moved {
			e.take(at)
		}
		return
	}
	if e.b.dirty && e.b.path != "" {
		e.held = true
		if moved {
			e.msg = "held, unsaved: cur is at " + tilde(at)
		}
		return
	}
	e.held = false
	if !ok {
		e.swap(&buffer{lines: [][]rune{{}}}, 0)
		e.msg = "cur names nothing ed edits"
		return
	}
	b, err := load(path)
	if err != nil {
		e.msg = err.Error()
		return
	}
	e.swap(b, line)
	e.take(at)
}

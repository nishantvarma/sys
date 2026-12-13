// swap puts b in ed's buffer, as follow does, with the cursor at line in
// normal mode and nothing pending or for . to repeat. The register and the
// last search stay, as across a reload.
func (e *editor) swap(b *buffer, line int) {
	e.b, e.caret, e.ext, e.goal = b, sel{}, false, 0
	e.mode, e.count, e.msg = normal, 0, ""
	e.unkept, e.owed = false, false
	e.typed, e.again, e.fed, e.seen = nil, nil, nil, b.edits
	e.noun, e.on = nil, nil
	if line > 0 {
		e.place(pos{line - 1, 0})
	}
}

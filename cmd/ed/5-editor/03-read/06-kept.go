// kept is the selection with its ends on runes, as normal holds it and
// history keeps it. In insert the later end steps back onto the last rune
// between them, so undo hands back the runes an edit took in either mode
// (recall), and esc leaves them selected (leaveInsert).
func (e *editor) kept() sel {
	if e.mode == insert {
		return later(e.b, e.caret, back)
	}
	return e.caret
}

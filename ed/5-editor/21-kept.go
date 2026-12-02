// kept is the selection as normal holds it and history keeps it, its ends
// on runes: in insert, whose ends sit between runes, the later steps back
// onto the last rune between them, so that undo hands back the runes an
// edit took in whichever mode it is done (recall), and esc leaves them
// selected (leaveInsert).
func (e *editor) kept() sel {
	if e.mode == e.ins {
		return later(e.b, e.caret, back)
	}
	return e.caret
}

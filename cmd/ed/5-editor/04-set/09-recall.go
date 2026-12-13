// recall sets the whole selection that came back from history, not just
// the head: undo hands back the range the edit worked on, ready to retry.
// It needs no clamp, which would take away the line break x rests on at
// col == len. History keeps the ends on runes (kept), so in insert the
// later end steps past its rune.
func (e *editor) recall(c sel) {
	if e.mode == insert {
		c = later(e.b, c, fwd)
	}
	e.caret = c
	e.ext = false
	e.goal = c.head.col
}

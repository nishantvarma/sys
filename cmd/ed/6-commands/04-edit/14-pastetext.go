// pasteText puts a terminal paste in at the caret, replacing a selection
// as p does. The terminal brackets a paste, so the block arrives as one
// key and costs one snapshot and one redraw. Control runes are stripped: a
// paste is text, not keys.
func (e *editor) pasteText(s string) {
	rs := slices.DeleteFunc([]rune(s), func(r rune) bool {
		return r != '\n' && r != '\t' && unicode.IsControl(r)
	})
	if len(rs) == 0 {
		return
	}
	e.b.snapshot(e.kept())
	e.owed = false
	var p pos
	if !e.caret.bare() {
		a, c := e.room(rs)
		p = e.b.over(a, c, rs)
	} else {
		p = e.b.paste(e.head(), rs)
	}
	if !e.mode.pastEnd() { // normal mode sits on the last rune
		p = back(e.b, p)
	}
	e.place(p)
}

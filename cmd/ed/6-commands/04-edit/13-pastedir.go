// pasteDir inserts reg after the cursor, or before it when before is set.
// A selection is replaced instead (room), whatever the direction, and what the
// cut takes is dropped, so reg is kept.
func (e *editor) pasteDir(before bool) {
	if len(e.reg) == 0 {
		return
	}
	e.b.snapshot(e.caret)
	if !e.caret.bare() {
		a, c := e.room(e.reg)
		e.place(back(e.b, e.b.over(a, c, e.reg)))
		return
	}
	h := e.head()
	if r := e.reg; r[len(r)-1] == '\n' { // line-wise: no mid-line split
		if before {
			e.place(back(e.b, e.b.paste(pos{h.line, 0}, r)))
			return
		}
		// the last line put in may be blank, so the caret stays on it
		p := e.b.paste(e.b.openLine(h.line), r[:len(r)-1])
		e.place(pos{p.line, p.col - 1})
		return
	}
	at := e.b.clamp(pos{h.line, h.col + 1}, true)
	if before {
		at = h
	}
	e.place(back(e.b, e.b.paste(at, e.reg)))
}

// pasteDir inserts reg after the cursor, or before it when before is set.
// A selection is replaced instead (room), whatever the direction, and what the
// cut takes is dropped, so reg is kept. Lines go in as lines, and split none.
func (e *editor) pasteDir(before bool) {
	b, h, r := e.b, e.head(), e.reg
	if len(r) == 0 {
		e.msg = "nothing copied"
		return
	}
	e.snapshot()
	switch lines := r[len(r)-1] == '\n'; {
	case !e.caret.bare():
		a, c := e.room(r)
		e.place(back(b, b.over(a, c, r)))
	case lines && before:
		e.place(back(b, b.paste(pos{h.line, 0}, r)))
	case lines:
		// the last line put in may be blank, so the caret stays on it
		p := b.paste(b.openLine(h.line), r[:len(r)-1])
		e.place(pos{p.line, p.col - 1})
	case before:
		e.place(back(b, b.paste(h, r)))
	default:
		at := b.clamp(pos{h.line, h.col + 1}, true)
		e.place(back(b, b.paste(at, r)))
	}
}

// reach puts the cursor on the rune a key was said on, as a click gives one,
// where a double click then finds its word (selHere); a drag moves the head
// alone, and a paste lands where it falls, past a line's end too. In an
// insert, or while Q records, what is typed is then no change . can type
// again, for the mouse is no key. It is false for a line not ed's.
func (e *editor) reach(ev outline.Key) bool {
	p, ok := e.spot(ev.Node, ev.At)
	if !ok {
		return false
	}
	switch ev.Name {
	case tty.KDrag:
		e.drag(p)
		return true
	case tty.KPaste:
		p = e.b.clamp(p, true)
		e.caret, e.ext = sel{p, p, false}, false
	default:
		e.ext = false
		e.point(p)
	}
	e.unkept = e.unkept || e.mode == insert || e.recording
	return true
}

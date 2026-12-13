// pointed takes the mouse, the three buttons working as in any pane
// (`doc/design/mouse.md`), and hands it to what is under it: a slot's bar
// (onBar), a view or a text (onView), or a terminal (onTerm), which keeps the
// mouse from a press on it until the release, even when the pointer leaves it.
// down is the button it pressed, a notch of the wheel too, and up the one it
// let go, whatever others are held (button). A middle press with shift held
// pastes instead, where typing goes, as st does. In the frame the eye follows
// the pointer into a pane, but not while it rests there: a pane crossed into
// takes the eye, but not one that came under it, as when a tab ends, and a key
// that gave the eye away keeps it.
func (v *window) pointed(m win.Mouse) {
	down, up := button(m.Buttons&^v.buttons), button(v.buttons&^m.Buttons)
	v.buttons = m.Buttons & 7
	p, x, y := v.under(m.At)
	before, _, _ := v.under(v.at)
	crossed := p != nil && p != before
	v.at = m.At
	if t := v.held; t != nil && t.term != nil && down == 0 {
		p = t
		x, y = v.cellOf(t, m.At)
	}
	switch {
	case down > 0 && down <= 3:
		v.selected = nil
	case up > 0:
		if v.selects != "" && v.held.isText() { // as ed's view does
			v.held.key(outline.Key{Name: tty.KMouseUp})
		}
		v.held, v.selects = nil, ""
	case crossed && m.Buttons == 0:
		v.s.focusOn(p)
	}
	switch {
	case down == 2 && m.Shift:
		v.w.Paste(tty.Primary)
	case p == nil:
		v.onBar(down, m.At)
	case p.term == nil:
		v.onView(p, m, down, x, y)
	default:
		v.onTerm(p, m, down, up, x, y)
	}
}

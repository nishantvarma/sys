// pointed takes the mouse, the three buttons working as in tmux
// (`doc/design/mouse.md`), and hands it to what is under it: the desk, which
// the hand has (handled), a view or a text (onView), or a terminal (onTerm),
// which keeps the mouse from a press on it until the release, even when the
// pointer leaves it. down is the button it pressed, a notch of the wheel too,
// and up the one it let go, whatever others are held (button). A middle press
// with shift held pastes instead, where typing goes, as st does. The eye
// follows the pointer, but not while it rests: a program crossed into takes
// the eye, but not one that came under it, as when a name goes, and a key that
// gave the eye away keeps it. A press where another program fills the tab is
// that one's, once it has the keys (release).
func (v *window) pointed(m win.Mouse) {
	down, up := button(m.Buttons&^v.buttons), button(v.buttons&^m.Buttons)
	v.buttons = m.Buttons & 7
	_, before := v.under(v.s.screen, v.at)
	_, p := v.under(v.s.screen, m.At)
	v.at, v.on = m.At, p
	o := v.seen(m.At)
	if down > 0 {
		v.s.notice = ""
	}
	switch {
	case down > 0 && down <= 3 && (o != nil || v.s.slot(p) != 0) &&
		v.held == nil && v.hand == nil && !v.sweeps:
		if o != nil {
			v.s.use(o)
		}
		v.s.front(p)
		v.clicked, v.buttons = true, 0
		v.release(true)
		return
	case down == 2 && m.Shift:
		v.w.Paste(tty.Primary)
		return
	case v.held == nil && v.handled(m, down):
		return
	case v.held != nil && v.held.term != nil && down == 0:
		p = v.held
	}
	switch {
	case down > 0 && down <= 3:
		v.selected = nil
	case up > 0:
		if v.selects != "" && v.held.isText() { // as ed's view does
			v.held.key(tree.Key{Name: tty.KMouseUp})
		}
		v.held, v.selects = nil, ""
	case p != nil && p != before && m.Buttons == 0:
		v.s.give(p)
	}
	if p == nil || v.s.slot(p) != 0 || o != nil && v.held == nil {
		return
	}
	x, y := v.cellOf(p, m.At)
	if p.term == nil {
		v.onView(p, m, down, x, y)
	} else {
		v.onTerm(p, m, down, up, x, y)
	}
}

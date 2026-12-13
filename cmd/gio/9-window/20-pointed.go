// pointed takes a mouse event, the three buttons working as in any pane
// (`doc/design/mouse`): a left press picks (pressedAt), on a slot's bar the
// tab named there too, and a move with it held drags a text's selection; a
// right press looks (look), a middle press hands on (do), or with shift
// held pastes (pastePrimary), and the wheel moves (wheel). On a terminal
// the mouse is as st has it (mouse), and a terminal pressed keeps it until
// the release, even when the pointer leaves it. In the frame the eye
// follows the pointer into a pane, but not while it rests there: a pane
// crossed into takes the eye, and a key that gave the eye away keeps it.
func (v *window) pointed(e pointer.Event, cw, h int) {
	at := e.Position.Round()
	was := v.buttons
	v.buttons = e.Buttons
	p, x, y, ok := v.under(at)
	crossed := ok && p != v.over
	v.over = p
	if t := v.held; t != nil && t.term != nil &&
		e.Kind&(pointer.Drag|pointer.Release) != 0 {
		p, ok = t, true
		x, y = v.cellOf(t, at)
	}
	onBar := slices.ContainsFunc(v.bars, func(b barHit) bool {
		return at.In(b.area)
	})
	if e.Kind == pointer.Release {
		if v.dragged && v.held.isText() { // as ed hears a drag end
			v.held.key(tty.KMouseUp, "")
		}
		v.held, v.dragged = nil, false
	}
	if crossed && v.frame && e.Kind == pointer.Move {
		v.s.focusOn(p)
	}
	switch {
	case e.Kind == pointer.Press && button(e.Buttons&^was) == 2 &&
		e.Modifiers.Contain(key.ModShift):
		v.s.pastePrimary()
	case onBar && e.Kind == pointer.Press &&
		e.Buttons.Contain(pointer.ButtonPrimary):
		v.pressedAt(at, cw, h) // a slot's bar, above its pane
	case ok && p.term != nil:
		if e.Kind == pointer.Press {
			v.held = p
		}
		v.mouse(p, e, was, x, y)
	case !ok, e.Kind == pointer.Release:
	case e.Kind == pointer.Press &&
		e.Buttons.Contain(pointer.ButtonPrimary):
		v.pressedAt(at, cw, h)
		v.held, v.from = p, image.Pt(x, y)
	case e.Kind == pointer.Drag && p == v.held && p.isText():
		v.dragged = v.dragged || image.Pt(x, y) != v.from
		if v.dragged {
			p.drag(x, y)
		}
	case e.Kind == pointer.Press &&
		e.Buttons.Contain(pointer.ButtonSecondary):
		v.look(p, x, y)
	case e.Kind == pointer.Press &&
		e.Buttons.Contain(pointer.ButtonTertiary):
		v.do(p, x, y)
	case e.Kind == pointer.Scroll && e.Scroll.Y != 0:
		p.wheel(e.Scroll.Y, e.Time)
	}
}

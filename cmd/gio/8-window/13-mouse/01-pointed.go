// pointed takes a mouse event, the three buttons working as in any pane
// (`doc/design/mouse.md`): a left press picks (pressedAt), on a slot's bar the
// tab named there too, which a middle press closes, and a move with it held
// drags (drag); a right press, or a double click (again), looks
// (look), a middle press hands on (do), or with shift held pastes
// (pastePrimary), and the wheel moves (wheel). On a terminal the mouse is as
// st has it (mouse), and a terminal pressed keeps it until the release, even
// when the pointer leaves it. In the frame the eye follows the pointer into a
// pane, but not while it rests there: a pane crossed into takes the eye, but
// not one that came under it, as when a tab ends, and a key that gave the eye
// away keeps it.
func (v *window) pointed(e pointer.Event) {
	at := e.Position.Round()
	was := v.buttons
	v.buttons = e.Buttons
	if e.Kind == pointer.Press {
		v.took = nil
	}
	p, x, y, ok := v.under(at)
	before, _, _, _ := v.under(v.at)
	crossed := ok && p != before
	v.at = at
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
	if crossed && e.Kind == pointer.Move {
		v.s.focusOn(p)
	}
	switch {
	case e.Kind == pointer.Press && button(e.Buttons&^was) == 2 &&
		e.Modifiers.Contain(key.ModShift):
		v.s.pastePrimary()
	case onBar && e.Kind == pointer.Press &&
		e.Buttons.Contain(pointer.ButtonPrimary):
		v.pressedAt(at) // a slot's bar, above its pane
	case onBar && e.Kind == pointer.Press &&
		e.Buttons.Contain(pointer.ButtonTertiary):
		v.pressedAt(at, "close") // as a browser's tab
	case ok && p.term != nil:
		if e.Kind == pointer.Press {
			v.held = p
		}
		v.mouse(p, e, was, x, y)
	case !ok, e.Kind == pointer.Release:
	case e.Kind == pointer.Press &&
		e.Buttons.Contain(pointer.ButtonPrimary):
		v.pressedAt(at)
		v.held = p
		if v.again(image.Pt(x, y), e.Time) && p.isText() {
			v.look(p, x, y) // a view hears its own (press)
		}
	case e.Kind == pointer.Drag && p == v.held:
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

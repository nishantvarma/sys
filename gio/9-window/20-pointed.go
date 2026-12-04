// pointed is a mouse event, the three buttons as in any pane
// (`design/mouse`): a left press picks (pressedAt), on a slot's bar the
// tab named there too, and a move with it held drags a text's selection; a
// right press looks (look), a middle one hands on (do), and the wheel
// moves (wheel), each on the pane under it; on a terminal, the mouse is
// as st has it (mouse), and one pressed keeps it, as st's window does,
// until its release, though the pointer leave it. In the frame the eye
// follows the pointer into a pane, not while it rests there: a pane
// crossed into takes it, and a key that gave it away keeps it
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
		v.held = nil
	}
	if crossed && v.frame && e.Kind == pointer.Move {
		v.s.focusOn(p)
	}
	switch {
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
		v.held = p
	case e.Kind == pointer.Drag && p == v.held:
		p.drag(x, y)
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

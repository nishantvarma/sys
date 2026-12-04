// mouse is the mouse on a terminal at cell x, y, kept on its screen, as
// st keeps a press on its own, was the buttons held before: a program
// that took the mouse has it, but with shift held, as st keeps it then
// (vt.Mousing); else a left press gives the eye and says the word there,
// a right one looks at it and a middle one hands it to the shell, as on
// any pane (`design/mouse`), each in the folder that printed it
// (folder), on the row drawn there, of hist while the view is back; and
// the wheel is st's (vt.Wheel), a notch once (notch).
func (v *window) mouse(p *pane, e pointer.Event, was pointer.Buttons, x,
	y int) {
	t, m := p.term, mods(e.Modifiers)
	cols, rows := t.Size()
	x, y = max(0, min(x, cols-1)), max(0, min(y, rows-1))
	switch {
	case e.Kind == pointer.Scroll && e.Scroll.Y != 0:
		if p.notch(e.Scroll.Y, e.Time) {
			t.Wheel(e.Scroll.Y < 0, x, y, m)
		}
		return
	case e.Kind == pointer.Scroll:
		return
	}
	if t.Mousing(m) {
		switch e.Kind {
		case pointer.Press:
			v.s.focusOn(p)
			t.Press(button(e.Buttons&^was), x, y, m)
		case pointer.Release:
			t.Release(button(was&^e.Buttons), x, y, m)
		case pointer.Move, pointer.Drag:
			t.Move(x, y, m)
		}
		return
	}
	if e.Kind != pointer.Press {
		return
	}
	word, dir := termword(t.Line(y-t.Back()), x), v.s.folder(p)
	switch button(e.Buttons &^ was) {
	case 1:
		v.s.focusOn(p)
		v.s.say(word, dir)
	case 2:
		v.s.handon(word, dir)
	case 3:
		v.lookat(word, dir)
	}
}

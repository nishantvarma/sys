// onView takes the mouse at cell x, y of p, a view or a text: a left press
// picks (pick), and a move with it held drags (drag), of which a view knows
// its own (lib/view); a middle press hands on (do), a right press looks
// (look), and the wheel moves (wheel).
func (v *window) onView(p *program, m win.Mouse, down, x, y int) {
	at := image.Pt(x, y)
	switch {
	case down == 1:
		v.held = p
		v.s.pick(p, v.press(at, m.Time), x, y)
	case down == 2:
		v.s.do(p, x, y)
	case down == 3:
		v.s.look(p, x, y)
	case down == 4:
		p.wheel(tty.KUp)
	case down == 5:
		p.wheel(tty.KDown)
	case p == v.held && (!p.isText() || v.drags(at)):
		p.drag(x, y)
	}
}

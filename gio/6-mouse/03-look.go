// look is a right press at cell x, y of p. On the view it is the view's
// own, as a terminal's press is (sys/view's mouse): enter on a row, the
// program's own open, and on the head's path a step there; on a text its
// word, or the selection, opens, as p opens it (lookat).
func (v *window) look(p *pane, x, y int) {
	if !p.isText() {
		press := tty.Key{Name: tty.KMouse, Button: tty.MRight,
			X: x + 1, Y: y + 1}
		if ev, theirs := p.v.Handle(press); theirs {
			p.send("key", ev)
		}
		return
	}
	v.lookat(p.clicked(x, y), v.s.dir)
}

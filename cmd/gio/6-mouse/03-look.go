// look is a right press at cell x, y of p. On a view the press is the view's
// own, as on the terminal (sys/view's mouse): on a row it is enter, and on the
// head's path a step there. On a text, the word or the selection there opens
// (lookat).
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

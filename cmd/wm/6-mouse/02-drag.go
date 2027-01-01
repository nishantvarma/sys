// drag is a move to cell x, y with the left button held: a view hears it as on
// the terminal (press), and a text's selection has its head there, as in ed.
func (p *program) drag(x, y int) {
	if !p.isText() {
		p.press(tty.MDrag, x, y)
		return
	}
	id, at := p.spot(x, y)
	p.click(tty.KDrag, id, at)
}

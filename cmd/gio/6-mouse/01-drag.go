// The mouse works in the window as in any pane (`doc/design/mouse.md`).

// drag is a move to cell x, y with the left button held: a view hears it as on
// the terminal (press), and a text's selection has its head there, as in ed.
func (p *pane) drag(x, y int) {
	if !p.isText() {
		p.press(tty.MDrag, x, y)
	} else if id, at := p.spot(x, y); id != "" {
		p.send("key", outline.Key{Name: tty.KDrag, Node: id, At: at})
	}
}

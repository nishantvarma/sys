// The mouse works in the window as in any pane (`doc/design/mouse`).

// drag is a move to cell x, y of a text with the left button held: the
// selection's head goes there, as in ed on the terminal.
func (p *pane) drag(x, y int) {
	if id, at := p.spot(x, y); id != "" && p.isText() {
		p.send("key", outline.Key{Name: tty.KDrag, Node: id, At: at})
	}
}

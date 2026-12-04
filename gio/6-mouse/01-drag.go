// the mouse in the window, the three buttons as in any pane
// (`design/mouse`): a left press picks (pressedAt), and a move with it
// held drags a text's selection; a right press looks at what it falls on,
// a middle one hands it to the shell, and the wheel moves

// drag is a move with the left button held to cell x, y of a text: the
// selection's head goes there, as a drag in ed on the terminal
func (p *pane) drag(x, y int) {
	if id, at := p.spot(x, y); id != "" && p.isText() {
		p.send("key", outline.Key{Name: tty.KDrag, Node: id, At: at})
	}
}

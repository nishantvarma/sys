// look is a right press at cell x, y of p. On a view the press is the view's
// own (press), enter on a row or on a part of the head's path. On a text, the
// word or the selection there opens (lookat), and the press is a left one
// first, as in ed on the terminal (`cmd/ed/4-view/19-mouse/01-mouse.go`).
func (s *fr) look(p *pane, x, y int) {
	if !p.isText() {
		p.press(tty.MRight, x, y)
		return
	}
	text := p.clicked(x, y)
	if i, at := p.lineAt(x, y); i >= 0 && !outline.Inside(p.tree, i, at) {
		p.click("", outline.At(p.tree.ID, i+1), at)
	}
	s.lookat(text, s.dir)
}

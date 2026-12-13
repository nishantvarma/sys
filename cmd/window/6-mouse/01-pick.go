// The mouse works in the window as in any pane (`doc/design/mouse.md`).

// pick is a left press at cell x, y of p, named by those before it (press):
// the eye goes to p, and the press to its text's line and rune, to the mode on
// its status line (modeWord), or to its view, which names its own (press).
func (s *fr) pick(p *pane, name string, x, y int) {
	s.focusOn(p)
	switch {
	case p.isText() && y == p.high-1:
		if mode := p.modeWord(x); mode != "" {
			p.key(outline.Key{Name: mode})
		}
	case p.isText():
		id, at := p.spot(x, y)
		p.click(name, id, at)
	default:
		p.press(tty.MLeft, x, y)
	}
}

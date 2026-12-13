// strips is a pane as the window draws it, one strip per row, a prompt over
// the last. It is empty until the pane's program draws.
func (p *pane) strips() []*strip {
	var lines []*strip
	switch {
	case p.term != nil:
		return screen(p.term)
	case p.isText():
		lines = p.source()
	case p.tree != nil:
		lines = p.list()
	}
	if (p.asking || p.one) && len(lines) > 0 {
		lines[len(lines)-1] = p.asked()
	}
	return lines
}

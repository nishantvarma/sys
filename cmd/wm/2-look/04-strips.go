// strips is what a program drew as the window draws it, one strip per row, a
// prompt over the last. It is empty until the program draws.
func (p *program) strips() []*strip {
	var lines []*strip
	switch {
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

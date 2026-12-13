// source is a text's pane as ed draws it on the terminal: the lines, scrolled
// to keep the cursor in sight, and the status line at the bottom.
func (p *pane) source() []*strip {
	if p.tree == nil || len(p.rows) == 0 {
		return nil
	}
	lines := make([]*strip, max(1, p.high-1))
	p.scroll(len(lines), max(1, p.cols-gutter))
	for y := range lines {
		lines[y] = &strip{}
		if i := p.first + y; i < len(p.rows) {
			lines[y] = p.line(i)
		}
	}
	return append(lines, p.foot())
}

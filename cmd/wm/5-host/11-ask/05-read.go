// read is what a program shows, as text: a view's rows, and of a terminal all
// that it holds, a line that it wrapped as one again, as tmux captures a pane.
func (p *program) read() string {
	if p.term == nil {
		return textOf(p.strips())
	}
	cols, rows := p.term.Size()
	all := []image.Point{{0, -p.term.Kept()}, {cols - 1, rows - 1}}
	return strings.TrimRight(marks(p.term, all), NL)
}

// called is the program that a pane's sentence begins with, and in a terminal
// of yours, or a pane that is on no desk, the one that runs there now.
func (p *pane) called() string {
	name := p.program
	if p.sentence() {
		name = p.run.Text
	}
	name, _, _ = strings.Cut(name, " ")
	return name
}

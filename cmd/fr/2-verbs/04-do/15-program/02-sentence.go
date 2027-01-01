// sentence is whether a pane runs a sentence, and is no terminal of yours.
func (p *pane) sentence() bool {
	return p.run.Text != "" && !desk.Terminal(p.run.Text)
}

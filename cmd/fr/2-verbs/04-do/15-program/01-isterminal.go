// isTerminal is whether a pane is one of the desk's that text can be for: a
// program runs there, and it is no view.
func (p *pane) isTerminal() bool {
	return p.in != "" && !p.dead &&
		!tree.Views.MatchString(p.run.Text)
}

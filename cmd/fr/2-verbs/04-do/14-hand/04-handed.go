// handed gives a pane text: a program that talks runs it, and a shell gets it
// after a space, as a paste, so that nothing in it runs.
func (p *pane) handed(text string) error {
	if !p.talks() {
		text = " " + strings.TrimSuffix(text, NL)
	}
	return p.typed(text)
}

// takes is why a pane takes no text from a hand, if it does not.
func (p *pane) takes() error {
	if p.busy() != "" {
		return errors.New("no shell at its prompt")
	}
	return nil
}

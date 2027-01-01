// talks is whether a text for p is a line to its program: one that a sentence
// started, t % python3 say, and that does not fill the screen as vi does.
func (p *program) talks() bool {
	return p.out == nil && p.term != nil && !p.term.Other() &&
		!desk.Terminal(p.run.Text)
}

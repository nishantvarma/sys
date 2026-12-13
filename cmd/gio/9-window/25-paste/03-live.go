// pasteLive is a person's paste: it takes a terminal's view live first, as a
// typed key does (typed), and studio send does not.
func (p *pane) pasteLive(text string) {
	if p.term != nil {
		p.term.Scroll(-p.term.Back())
	}
	p.paste(text)
}

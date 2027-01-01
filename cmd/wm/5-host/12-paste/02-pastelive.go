// pasteLive is a person's paste: it takes a terminal's view live first, as a
// typed key does (typed), and fr type does not.
func (p *program) pasteLive(text string) {
	if p.term != nil {
		live(p.term)
	}
	p.paste(text)
}

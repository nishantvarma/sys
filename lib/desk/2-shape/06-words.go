// words are the words of a shape in turn, each a place that names go to.
func (p *Part) words() (out []*Part) {
	if p.Kids == nil {
		return []*Part{p}
	}
	for _, k := range p.Kids {
		out = append(out, k.words()...)
	}
	return out
}

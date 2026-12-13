func (v *Term) index() {
	v.up = map[*outline.Node]*outline.Node{}
	var walk func(p *outline.Node)
	walk = func(p *outline.Node) {
		for _, k := range p.Kids {
			v.up[k] = p
			walk(k)
		}
	}
	walk(v.last)
}

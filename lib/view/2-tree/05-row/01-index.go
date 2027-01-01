func (v *Term) index() {
	v.up = map[*tree.Node]*tree.Node{}
	var walk func(p *tree.Node)
	walk = func(p *tree.Node) {
		for _, k := range p.Kids {
			v.up[k] = p
			walk(k)
		}
	}
	walk(v.last)
}

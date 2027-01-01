// open are the parts of p where something shows. Any other takes no room.
func (p *Part) open() (out []*Part) {
	for _, k := range p.Kids {
		if k.Show != nil || len(k.open()) > 0 {
			out = append(out, k)
		}
	}
	return out
}

// tree is all that a desk has.
func (d *Desk) tree() *Spot {
	s := &Spot{Line: &d.Line}
	d.grow(s)
	return s
}

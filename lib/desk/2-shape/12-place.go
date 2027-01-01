// place gives p a room, and each open part of it a share. A gap is between two
// of them, W letters beside one another and H rows above.
func (p *Part) place(r, gap Place) error {
	if p.Kids == nil && r.H < p.floor("/") {
		return errRoom
	}
	p.Ats = append(p.Ats, r)
	p.At = p.Ats[0]
	p.At.W, p.At.H = r.X+r.W-p.At.X, r.Y+r.H-p.At.Y
	_, n := r.along(p.Op)
	_, between := gap.along(p.Op)
	all, ends, err := p.fit(*n, *between)
	if err != nil {
		return err
	}
	from := 0
	for i, k := range all {
		in := r
		at, size := in.along(p.Op)
		*at, *size = *at+from, ends[i]-from
		if err := k.place(in, gap); err != nil {
			return err
		}
		from = ends[i] + *between
	}
	return nil
}

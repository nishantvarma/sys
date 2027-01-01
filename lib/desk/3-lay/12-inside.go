// inside pours a group into a place, and each group in it into the place that
// it gets of that, less a row for its tag. One that is away has none, nor the
// others where one is full; and one that the hand placed on the desk has its
// own, but on a Flat one. What does not show is laid all the same, where there
// is room for all: who asks is told what is wrong, and what it would show.
func (d *Desk) inside(s *Spot, in Place) error {
	full, turn := d.full(s), []*Spot(nil)
	for _, k := range s.Kids {
		k.At, k.Hand = Place{}, false
		switch {
		case full != nil && k != full:
		case k.Line.Mark == "-" && k.Line != s.Line:
		case s.In == nil && k.written() && !d.Flat &&
			k.Line.At != nil && k != full:
			k.At, k.Hand = k.Line.At.Within(in), true
		default:
			turn = append(turn, k)
		}
	}
	p, err := d.fill(s, turn, in)
	if err != nil {
		return err
	}
	for _, w := range p.words() {
		w.Show = w.Show[:len(w.Ats)]
		for i, k := range w.Show {
			k.At = w.Ats[i]
		}
	}
	s.Shape, s.Edges = p, d.edges(s, p, p)
	for _, k := range s.Kids {
		if k.Kids == nil {
			continue
		}
		at := cmp.Or(k.At, anywhere)
		at.Y, at.H = at.Y+1, at.H-1
		if err := d.inside(k, at); err != nil {
			return err
		}
		if k.Hand {
			k.Edges = append(k.Edges, k.Line.sides(k.At, in)...)
		} else if k.Shows() {
			s.Edges = append(s.Edges, k.Edges...)
		}
	}
	return nil
}

// grow gives a group its tabs: what it is itself, where that runs something or
// there is no other, the names under it, and those of its kinds. One that has
// names is a group again, and so is each line of the desk; but a name of a
// kind is a tab, whatever stands under it.
func (d *Desk) grow(s *Spot) {
	l := s.Line
	if s.Run.Text != "" || len(l.List()) == 0 {
		s.Kids = append(s.Kids, &Spot{Line: l, In: s, Run: s.Run})
	}
	for _, n := range d.names(l) {
		k := &Spot{Line: n, In: s, Run: d.run(s.Run.Group, l, n)}
		if k.written() && (s.In == nil || len(n.List()) > 0) {
			k.Run = d.run(k.Run.Path(), n, n)
			d.grow(k)
		}
		s.Kids = append(s.Kids, k)
	}
}

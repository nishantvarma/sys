// For is the spot of a run, or where that is gone its group, or else the desk.
func (s *Spot) For(r Run) *Spot {
	return cmp.Or(s.of(r.Path()), s.of(r.Group), s)
}

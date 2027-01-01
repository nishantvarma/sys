// Shows is whether a spot has a place in its group.
func (s *Spot) Shows() bool { return s.At != Place{} }

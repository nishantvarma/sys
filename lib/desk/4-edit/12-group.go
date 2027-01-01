// group is the one that a tab is in, or a group itself.
func (s *Spot) group() *Spot {
	if s.Kids == nil {
		return s.In
	}
	return s
}

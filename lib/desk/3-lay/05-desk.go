// desk is the group of all that a spot is in.
func (s *Spot) desk() *Spot {
	in := s.around()
	return in[len(in)-1]
}

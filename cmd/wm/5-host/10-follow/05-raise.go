// raise lays the group on the desk that a run is in on top of the others that
// the hand placed, if it is such a one (order).
func (s *host) raise(r desk.Run) {
	name := s.desk.Top(r).Line.Name
	s.raised = append(slices.DeleteFunc(s.raised, func(o string) bool {
		return o == name
	}), name)
}

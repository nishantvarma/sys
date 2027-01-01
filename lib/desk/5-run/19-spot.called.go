// called is a name as fr finds it from anywhere: alone, or by its path where
// it is deeper than in a group on the desk, or one before it is called so.
func (s *Spot) called(r Run) string {
	name := cmp.Or(r.Name, r.Group)
	if k := s.find(name); k == nil || !k.Run.Is(r) {
		return r.Path()
	}
	return name
}

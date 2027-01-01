// kid is the one in a group that has a name, or nil: a tab before the group
// itself, where both are called so. On the desk it is a group.
func (s *Spot) kid(name string) (kid *Spot) {
	for _, k := range s.Kids {
		if k.Line.Name == name && (s.In != nil || k.Kids != nil) {
			kid = k
		}
	}
	return kid
}

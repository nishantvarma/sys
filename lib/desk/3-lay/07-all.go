// All are a spot and all that it has at any depth, a group before its tabs.
func (s *Spot) All() []*Spot {
	out := []*Spot{s}
	for _, k := range s.Kids {
		out = append(out, k.All()...)
	}
	return out
}

// Holds is whether a spot is that of a run, or has it at any depth.
func (s *Spot) Holds(r Run) bool {
	return s.Run.Is(r) || slices.ContainsFunc(s.Kids,
		func(k *Spot) bool { return k.Holds(r) })
}

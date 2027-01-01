// written is whether a spot has a line in its group, and is not of a kind.
func (s *Spot) written() bool {
	return slices.Contains(s.In.Line.Kids, s.Line)
}

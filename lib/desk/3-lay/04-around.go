// around are a spot and the groups that it is in, out to the desk.
func (s *Spot) around() (out []*Spot) {
	for ; s != nil; s = s.In {
		out = append(out, s)
	}
	return out
}

// like are the groups on the desk in which something runs that a pattern fits,
// but for what they have from a kind.
func (s *Spot) like(name string) (out []*Spot) {
	fits := pattern(name)
	for _, g := range s.Kids {
		if slices.ContainsFunc(g.All(), func(k *Spot) bool {
			says := k.Line.says()
			return says != "" && fits(says) && k.written()
		}) {
			out = append(out, g)
		}
	}
	return out
}

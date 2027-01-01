// find is the spot that a word of fr names, said at another, or nil: a tab of
// the group that this is in, or of one around that, or one by its path, or the
// first that is called so in a group on the desk. After a % its path goes
// first, for so fr names says it (Called).
func (s *Spot) find(name string) *Spot {
	bare, desk := strings.TrimPrefix(name, "%"), s.desk()
	if bare != name && desk.of(bare) != nil {
		return desk.of(bare)
	}
	for _, g := range append(s.around(), desk.Kids...) {
		if k := g.kid(bare); k != nil && k.Line != g.Line {
			return k
		}
	}
	return desk.of(bare)
}

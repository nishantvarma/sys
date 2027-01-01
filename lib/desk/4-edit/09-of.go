// of is the spot that has a path, web/db, or a line with that window's number,
// 0x2c00007, or nil.
func (s *Spot) of(path string) *Spot {
	if s.Run.Path() == path || s.Run.Text == path && Window(path) != 0 {
		return s
	}
	for _, k := range s.Kids {
		if on := k.of(path); on != nil {
			return on
		}
	}
	return nil
}

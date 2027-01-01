// says is the colour of the first cue that a tab says, of all in a group, or
// "": of the dots, or of the others.
func (s *host) says(of *desk.Spot, dot bool) string {
	for _, c := range cues {
		for _, k := range of.All() {
			p := s.program(k.Run)
			if c.dot == dot && p != nil && c.word(p) != "" {
				return c.colour
			}
		}
	}
	return ""
}

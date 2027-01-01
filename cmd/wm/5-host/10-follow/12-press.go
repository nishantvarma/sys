// press is a click on a name, which gives its group the eye. One whose program
// runs shows at once; so does a group's own, which takes off the shape that
// the group has, and runs again if it has ended; and so does one with a place
// of its own. Any other runs out of sight, till it says something (said).
func (s *host) press(name string, from desk.Run) error {
	n, err := s.desk.Find(name, from)
	if err != nil {
		return err
	}
	r, p := n.Run, s.program(n.Run)
	if p != nil && p.gone && r.Name == "" {
		s.drop(p) // and follow starts another
	} else if (p == nil || p.gone) && r.Name != "" && n.Line.At == nil {
		s.front(s.on(r))
		if !slices.ContainsFunc(s.programs, func(p *program) bool {
			return p.due && p.run.Is(r)
		}) {
			s.start(r).due = true
		}
		return nil
	}
	_, err = s.word("press", "", r)
	return err
}

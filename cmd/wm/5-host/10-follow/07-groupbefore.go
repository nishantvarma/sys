// groupBefore is the program that had the eye last of those in another group
// than the one with the eye, or nil. It is where ` tab goes (back), and the
// line around its group says so (group).
func (s *host) groupBefore() *program {
	for _, p := range s.programs {
		if p.run.Group != s.eye.run.Group {
			return p
		}
	}
	return nil
}

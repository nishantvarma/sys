// program is what runs for a name, or ran, or nil. One that a click started is
// none till it says something (said). The name's path is made once, for each
// sign on a tag asks for it too.
func (s *host) program(r desk.Run) *program {
	path := r.Path()
	for _, p := range s.programs {
		if p.run.Path() == path && !p.due {
			return p
		}
	}
	return nil
}

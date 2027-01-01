// leads is the program of a line that leads a session, or nil. What a terminal
// starts is in that, as long as it does not leave it.
func (s *host) leads(session int) *program {
	for _, p := range s.programs {
		if p.cmd != nil && p.cmd.Process.Pid == session {
			return p
		}
	}
	return nil
}

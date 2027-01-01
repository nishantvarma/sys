// hold does an act on the desk as it is here, and why is what was wrong as it
// was to be written. It is written once that can be, unless another hand wrote
// the text since (load).
func (s *host) hold(do func(*desk.Desk) error, why error) error {
	d, err := s.load()
	if err != nil {
		return err
	}
	again := s.held != nil
	if !again { // it was tried just now
		s.stuck, s.over = why, d.String()
	}
	if err = do(d); err == nil {
		d, err = d.Copy()
	}
	if err != nil {
		return err
	}
	s.held = d
	if again && desk.Hold("none", func(now *desk.Desk) error {
		if now.String() != s.over {
			return s.stuck
		}
		return state.Put(state.Path("desk", "none"),
			[]byte(d.String()))
	}) == nil {
		s.held, s.stuck = nil, nil
	}
	return nil
}

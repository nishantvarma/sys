// named is what a name means to who reads it or types to it (desk.Means). Of a
// window that no line started there is nothing to read.
func (s *host) named(name string, from desk.Run) (*program, error) {
	r, err := s.desk.Means(name, from)
	if err != nil {
		return nil, err
	}
	if desk.Window(r.Text) != 0 {
		return nil, fmt.Errorf("%%%s has no terminal, for no line "+
			"started it", s.desk.Called(r))
	}
	if p := s.program(r); p != nil {
		return p, nil
	}
	return nil, fmt.Errorf("%s has not run yet", r.Path())
}

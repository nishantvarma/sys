// back is what - is to a word: to go to, the group before; and to show, the
// tab that the group showed before, if it is there still.
func (s *host) back(word string, from desk.Run) (desk.Run, error) {
	if p := s.groupBefore(); word == "go" && p != nil {
		return p.run, nil
	}
	for _, p := range s.programs {
		if word != "go" && p.before && p.run.Group == from.Group {
			return p.run, nil
		}
	}
	return from, errors.New("there is none before")
}

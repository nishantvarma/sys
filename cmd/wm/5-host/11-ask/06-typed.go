// typed gives a name a text, and refuses where what runs there would read it
// as its keys (busy), but for force.
func (s *host) typed(word, name, text string, from desk.Run) error {
	p, err := s.named(name, from)
	switch {
	case err != nil:
		return err
	case word == "type" && p.busy() != "":
		return fmt.Errorf("%s runs in %s", p.busy(), name)
	case !p.sent(text):
		return errors.New(name + " ended")
	}
	return nil
}

// handed gives text to the terminal that had the eye last, or else the first
// there is, and shows it, as fr hand asks. A program there that talks runs it,
// and the eye stays. Your shell at its prompt is given it after a space, and
// the eye goes there, for Return. Any other program would read the text as its
// keys, so that is an error, as in tmux
// (`cmd/fr/2-verbs/04-do/14-hand/01-hand.go`).
func (s *host) handed(text string) error {
	word, line := "go", " "+strings.TrimSuffix(text, NL)
	var r desk.Run
	if p := s.last(true); p != nil {
		switch r = p.run; {
		case p.talks():
			word, line = "show", text
		case p.busy() != "":
			return errors.New("no shell at its prompt")
		}
	} else { // none has run yet, and one does as it shows
		var err error
		if r, err = s.desk.Shell(); err != nil {
			return err
		}
	}
	if _, err := s.word(word, "", r); err != nil {
		return err
	}
	s.program(r).sent(line)
	return nil
}

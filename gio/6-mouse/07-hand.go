// hand pastes text in the panel's terminal, after a space, as studio
// hand asks (`studio/5-verbs/19-handverb.go`): the panel shown again if
// hidden, the eye going there, and waiting there for Return; but only
// while its shell waits at its prompt, for a program there would read
// it as its keys (prompting): with none there, that is the error, as
// in tmux (`studio/5-verbs/21-handed.go`)
func (s *studio) hand(text string) error {
	t := s.panes[s.panel]
	if t == nil || t.term == nil || t.gone || !s.prompting(t) {
		return errors.New("no shell at its prompt")
	}
	if text != "" {
		s.show(s.panel, t)
		t.term.Paste(" " + text)
	}
	return nil
}
